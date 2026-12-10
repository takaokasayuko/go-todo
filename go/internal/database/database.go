package database

import (
	"fmt"

	"github.com/takaoka/go-todo/internal/config"
	"github.com/takaoka/go-todo/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// New は DB に接続し、マイグレーションまで済ませた *gorm.DB を返す（= プロバイダ）
func New(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}
	if err := db.AutoMigrate(&model.Todo{}); err != nil {
		return nil, fmt.Errorf("failed to migrate: %w", err)
	}
	return db, nil
}
