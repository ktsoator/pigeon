package startup

import (
	"context"

	"gorm.io/gorm"

	"github.com/ktsoator/pigeon/internal/config"
	"github.com/ktsoator/pigeon/internal/database"
)

func OpenPostgres(ctx context.Context) (config.Config, *gorm.DB, func() error, error) {
	cfg, err := config.Load()
	if err != nil {
		return config.Config{}, nil, nil, err
	}

	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return config.Config{}, nil, nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return config.Config{}, nil, nil, err
	}
	return cfg, db, sqlDB.Close, nil
}
