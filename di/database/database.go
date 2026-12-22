package database

import (
	"DevOpsMiniProject/di/config"
	"DevOpsMiniProject/entity"
	"fmt"
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

const connectAttempts = 5

func InitDatabase(cfg *config.DatabaseConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", cfg.User, cfg.Pass, cfg.Host, cfg.Port, cfg.DBName)

	var lastErr error
	for attempt := 1; attempt <= connectAttempts; attempt++ {
		db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
			TranslateError: true,
		})
		if err == nil {
			return db, nil
		}
		lastErr = err
		log.Printf("database not ready (attempt %d/%d): %v", attempt, connectAttempts, err)
		if attempt < connectAttempts {
			time.Sleep(time.Duration(attempt) * 2 * time.Second) // 2s, 4s, 6s, 8s
		}
	}
	return nil, fmt.Errorf("connect after %d attempts: %w", connectAttempts, lastErr)
}

func MigrateDatabase(db *gorm.DB) error {
	return db.AutoMigrate(&entity.User{})
}
