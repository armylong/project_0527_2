package main

import (
	"fmt"
	"os"

	"webhook-replay-api/src/config"
	"webhook-replay-api/src/db"

	"gorm.io/gorm"
)

func main() {
	fmt.Println("Resetting database...")

	cfg := config.Load()

	if err := db.Initialize(cfg); err != nil {
		fmt.Printf("Failed to initialize database: %v\n", err)
		os.Exit(1)
	}

	database := db.GetDB()

	if err := resetDatabase(database); err != nil {
		fmt.Printf("Failed to reset database: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Database reset successfully!")
}

func resetDatabase(database *gorm.DB) error {
	tables := []string{
		"replay_jobs",
		"delivery_events",
		"signature_checks",
		"delivery_reports",
		"failure_reasons",
		"webhook_subscriptions",
		"retry_policies",
		"developer_apps",
		"app_cooldowns",
	}

	for _, table := range tables {
		if err := database.Exec("DELETE FROM " + table).Error; err != nil {
			return err
		}
	}

	return nil
}
