package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type OutboxRepository struct {
	db *gorm.DB
}

func NewOutboxRepository(db *gorm.DB) *OutboxRepository {
	return &OutboxRepository{db: db}
}

type outboxRow struct {
	MessageID string
}

func (outboxRow) TableName() string {
	return "message_outbox"
}

func (r *OutboxRepository) NextPending(ctx context.Context) (string, error) {
	var row outboxRow
	err := r.db.WithContext(ctx).
		Where("published_at IS NULL AND next_attempt_at <= statement_timestamp()").
		Order("next_attempt_at, created_at, message_id").
		Limit(1).
		Find(&row).Error
	return row.MessageID, err
}

func (r *OutboxRepository) MarkPublished(ctx context.Context, messageID string) error {
	return r.db.WithContext(ctx).
		Model(&outboxRow{}).
		Where("message_id = ? AND published_at IS NULL", messageID).
		UpdateColumn("published_at", gorm.Expr("statement_timestamp()")).Error
}

func (r *OutboxRepository) RetryAfter(ctx context.Context, messageID string, delay time.Duration) error {
	return r.db.WithContext(ctx).
		Model(&outboxRow{}).
		Where("message_id = ? AND published_at IS NULL", messageID).
		UpdateColumn("next_attempt_at", availableAfter(delay)).Error
}
