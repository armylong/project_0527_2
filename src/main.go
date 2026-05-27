package main

import (
	"fmt"
	"log"

	"webhook-replay-api/src/api"
	"webhook-replay-api/src/config"
	"webhook-replay-api/src/db"
	"webhook-replay-api/src/seed"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	cfg := config.Load()

	if err := db.Initialize(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	seed.InitializeSeedData(db.GetDB())

	app := fiber.New(fiber.Config{
		AppName:      "Webhook Replay API",
		ServerHeader: "Fiber",
	})

	app.Use(cors.New())

	api.SetupRoutes(app)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"name":    "Webhook Replay API",
			"version": "1.0.0",
			"status":  "running",
		})
	})

	log.Printf("Starting server on port %s", cfg.ServerPort)
	if err := app.Listen(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func printEndpoints() {
	endpoints := []string{
		"GET    /                                    - Health check",
		"GET    /health                              - Health check",
		"POST   /api/v1/apps                         - Create developer app",
		"GET    /api/v1/apps                         - List developer apps",
		"GET    /api/v1/apps/:id                     - Get developer app",
		"PUT    /api/v1/apps/:id                     - Update developer app",
		"DELETE /api/v1/apps/:id                     - Delete developer app",
		"POST   /api/v1/subscriptions                - Create webhook subscription",
		"GET    /api/v1/subscriptions                - List webhook subscriptions",
		"GET    /api/v1/subscriptions/:id             - Get webhook subscription",
		"PUT    /api/v1/subscriptions/:id             - Update webhook subscription",
		"DELETE /api/v1/subscriptions/:id             - Delete webhook subscription",
		"GET    /api/v1/subscriptions/app/:app_id     - Get subscriptions by app",
		"POST   /api/v1/events                        - Create delivery event",
		"GET    /api/v1/events                        - List delivery events",
		"GET    /api/v1/events/:id                    - Get delivery event",
		"GET    /api/v1/events/app/:app_id           - Get events by app",
		"GET    /api/v1/events/failed/:app_id         - Get failed events",
		"POST   /api/v1/replay/jobs/build             - Build replay jobs",
		"POST   /api/v1/replay/jobs/:job_id/mark-result - Mark replay result",
		"GET    /api/v1/replay/jobs                   - List replay jobs",
		"GET    /api/v1/replay/jobs/:id                - Get replay job",
		"GET    /api/v1/replay/jobs/app/:app_id       - Get jobs by app",
		"GET    /api/v1/reports/failures              - Query failure reports",
		"GET    /api/v1/reports/daily                 - Generate daily report",
		"GET    /api/v1/reports                       - List reports",
		"GET    /api/v1/reports/:id                    - Get report",
		"POST   /api/v1/retry-policies                 - Create retry policy",
		"GET    /api/v1/retry-policies                 - List retry policies",
		"GET    /api/v1/retry-policies/:id             - Get retry policy",
		"PUT    /api/v1/retry-policies/:id             - Update retry policy",
		"DELETE /api/v1/retry-policies/:id             - Delete retry policy",
		"GET    /api/v1/signature-checks              - List signature checks",
		"GET    /api/v1/signature-checks/event/:event_id - Get signature check by event",
	}

	fmt.Println("Available Endpoints:")
	for _, ep := range endpoints {
		fmt.Println(ep)
	}
}
