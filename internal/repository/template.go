package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/ktsoator/pigeon/internal/domain"
)

type TemplateRepository struct {
	db *gorm.DB
}

func NewTemplateRepository(db *gorm.DB) *TemplateRepository {
	return &TemplateRepository{db: db}
}

type templateRow struct {
	TemplateID string `gorm:"type:uuid;primaryKey;default:(-)"`
	SourceID   string
	Name       string
	Subject    string
	Content    string
	Channel    int16
	Status     int16 `gorm:"default:(-)"`
}

func (templateRow) TableName() string {
	return "message_templates"
}

func (r *TemplateRepository) CreateTemplate(ctx context.Context, template domain.Template) (string, error) {
	record := templateRow(template)
	err := r.db.WithContext(ctx).Create(&record).Error
	return record.TemplateID, err
}

func (r *TemplateRepository) FindTemplate(ctx context.Context, templateID string) (domain.Template, error) {
	var record templateRow
	err := r.db.WithContext(ctx).Where(&templateRow{TemplateID: templateID}).Take(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Template{}, domain.ErrTemplateNotFound
	}
	return domain.Template(record), err
}

func (r *TemplateRepository) UpdateTemplate(ctx context.Context, templateID string, update domain.TemplateUpdate) (domain.Template, error) {
	changes := make(map[string]any)
	if update.SourceID != nil {
		changes["source_id"] = *update.SourceID
	}
	if update.Name != nil {
		changes["name"] = *update.Name
	}
	if update.Subject != nil {
		changes["subject"] = *update.Subject
	}
	if update.Content != nil {
		changes["content"] = *update.Content
	}
	if update.Channel != nil {
		changes["channel"] = *update.Channel
	}

	var record templateRow
	result := r.db.WithContext(ctx).
		Model(&record).
		Where(map[string]any{"template_id": templateID}).
		Clauses(clause.Returning{}).
		Updates(changes)
	if result.Error != nil {
		return domain.Template{}, result.Error
	}
	if result.RowsAffected == 0 {
		return domain.Template{}, domain.ErrTemplateNotFound
	}
	return domain.Template(record), nil
}

func (r *TemplateRepository) DeleteTemplate(ctx context.Context, templateID string) error {
	result := r.db.WithContext(ctx).
		Where(map[string]any{"template_id": templateID}).
		Delete(&templateRow{})
	if errors.Is(result.Error, gorm.ErrForeignKeyViolated) {
		return domain.ErrTemplateInUse
	}
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrTemplateNotFound
	}
	return nil
}
