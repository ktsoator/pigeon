package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/ktsoator/pigeon/internal/domain"
)

type MessageRepository struct {
	db *gorm.DB
}

func NewMessageRepository(db *gorm.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

type messageRow struct {
	MessageID    string      `gorm:"type:uuid;primaryKey;default:(-)"`
	TemplateID   string      `gorm:"type:uuid"`
	Template     templateRow `gorm:"foreignKey:TemplateID;references:TemplateID"`
	Recipient    string
	TemplateData map[string]any `gorm:"type:jsonb;serializer:json"`
	Status       string         `gorm:"default:(-)"`
	Attempts     int64
}

func (messageRow) TableName() string {
	return "messages"
}

func (r *MessageRepository) EnqueueMessage(ctx context.Context, templateID, recipient string, data map[string]string) (string, string, error) {
	templateData := make(map[string]any, len(data))
	for key, value := range data {
		templateData[key] = value
	}

	message := messageRow{
		TemplateID:   templateID,
		Recipient:    recipient,
		TemplateData: templateData,
	}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit(clause.Associations).Create(&message).Error; err != nil {
			if errors.Is(err, gorm.ErrForeignKeyViolated) {
				return domain.ErrTemplateNotFound
			}
			return err
		}

		return tx.Create(&outboxRow{MessageID: message.MessageID}).Error
	})
	if err != nil {
		return "", "", err
	}

	return message.MessageID, message.Status, nil
}

func (r *MessageRepository) FindMessage(ctx context.Context, messageID string) (string, string, error) {
	var record messageRow
	err := r.db.WithContext(ctx).
		Select("message_id", "status").
		Where(map[string]any{"message_id": messageID}).
		Take(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", domain.ErrMessageNotFound
	}
	return record.MessageID, record.Status, err
}

// ClaimMessage commits the claim before returning the message to the Worker.
// A nil message means the row is missing, finished, or temporarily unavailable.
func (r *MessageRepository) ClaimMessage(ctx context.Context, messageID string, lease time.Duration) (*domain.ClaimedMessage, error) {
	var claimed *domain.ClaimedMessage
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var message messageRow
		result := tx.InnerJoins("Template").
			Where("messages.message_id = ?", messageID).
			Where("messages.status IN ? AND messages.available_at <= statement_timestamp()",
				[]string{domain.MessageStatusPending, domain.MessageStatusProcessing}).
			Clauses(clause.Locking{
				Strength: clause.LockingStrengthUpdate,
				Table:    clause.Table{Name: clause.CurrentTable},
				Options:  clause.LockingOptionsSkipLocked,
			}).
			Limit(1).
			Find(&message)
		if result.Error != nil {
			return fmt.Errorf("select available message %s: %w", messageID, result.Error)
		}
		if result.RowsAffected == 0 {
			return nil
		}

		attempt := message.Attempts + 1
		err := tx.Model(&messageRow{MessageID: message.MessageID}).Updates(map[string]any{
			"status":       domain.MessageStatusProcessing,
			"attempts":     attempt,
			"available_at": availableAfter(lease),
		}).Error
		if err != nil {
			return fmt.Errorf("claim message %s: %w", message.MessageID, err)
		}

		claimed = &domain.ClaimedMessage{
			ID:        message.MessageID,
			Recipient: message.Recipient,
			Channel:   message.Template.Channel,
			Subject:   message.Template.Subject,
			Content:   message.Template.Content,
			Data:      message.TemplateData,
			Attempt:   attempt,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return claimed, nil
}

func (r *MessageRepository) CompleteMessage(ctx context.Context, message domain.ClaimedMessage, status string) error {
	return r.updateClaimedMessage(ctx, message, map[string]any{"status": status})
}

func (r *MessageRepository) RetryMessage(ctx context.Context, message domain.ClaimedMessage, delay time.Duration) error {
	return r.updateClaimedMessage(ctx, message, map[string]any{
		"status":       domain.MessageStatusPending,
		"available_at": availableAfter(delay),
	})
}

func (r *MessageRepository) updateClaimedMessage(ctx context.Context, message domain.ClaimedMessage, changes map[string]any) error {
	result := r.db.WithContext(ctx).
		Model(&messageRow{MessageID: message.ID}).
		Where(map[string]any{"status": domain.MessageStatusProcessing, "attempts": message.Attempt}).
		Updates(changes)
	if result.Error != nil {
		return fmt.Errorf("update message %s: %w", message.ID, result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("message %s is no longer on attempt %d", message.ID, message.Attempt)
	}
	return nil
}

func availableAfter(delay time.Duration) clause.Expr {
	return gorm.Expr("statement_timestamp() + make_interval(secs => CAST(? AS double precision))", delay.Seconds())
}
