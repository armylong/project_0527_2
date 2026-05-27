package db

import (
	"log"
	"os"
	"path/filepath"

	"webhook-replay-api/src/config"
	"webhook-replay-api/src/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Initialize(cfg *config.Config) error {
	dir := filepath.Dir(cfg.DatabasePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	db, err := gorm.Open(sqlite.Open(cfg.DatabasePath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return err
	}

	if err := runMigrations(db); err != nil {
		return err
	}

	DB = db
	log.Println("Database initialized successfully")
	return nil
}

func runMigrations(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.DeveloperApp{},
		&models.WebhookSubscription{},
		&models.DeliveryEvent{},
		&models.FailureReason{},
		&models.ReplayJob{},
		&models.SignatureCheck{},
		&models.RetryPolicy{},
		&models.DeliveryReport{},
		&models.AppCooldown{},
	)
}

func GetDB() *gorm.DB {
	return DB
}

func Close() error {
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
