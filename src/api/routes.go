package api

import (
	"webhook-replay-api/src/controllers"
	"webhook-replay-api/src/db"
	"webhook-replay-api/src/repositories"
	"webhook-replay-api/src/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func SetupRoutes(app *fiber.App) {
	app.Use(recover.New())
	app.Use(logger.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})

	database := db.GetDB()

	appRepo := repositories.NewDeveloperAppRepository(database)
	subRepo := repositories.NewWebhookSubscriptionRepository(database)
	eventRepo := repositories.NewDeliveryEventRepository(database)
	reasonRepo := repositories.NewFailureReasonRepository(database)
	jobRepo := repositories.NewReplayJobRepository(database)
	sigRepo := repositories.NewSignatureCheckRepository(database)
	policyRepo := repositories.NewRetryPolicyRepository(database)
	reportRepo := repositories.NewDeliveryReportRepository(database)
	cooldownRepo := repositories.NewAppCooldownRepository(database)

	appService := services.NewDeveloperAppService(appRepo)
	subService := services.NewWebhookSubscriptionService(subRepo)
	eventService := services.NewDeliveryEventService(eventRepo, sigRepo, reasonRepo, cooldownRepo)
	jobService := services.NewReplayJobService(jobRepo, eventRepo, sigRepo, appRepo, cooldownRepo)
	reportService := services.NewFailureReportService(eventRepo, reasonRepo, reportRepo, sigRepo)
	policyService := services.NewRetryPolicyService(policyRepo)
	sigService := services.NewSignatureCheckService(sigRepo)

	appCtrl := controllers.NewDeveloperAppController(appService)
	subCtrl := controllers.NewWebhookSubscriptionController(subService)
	eventCtrl := controllers.NewDeliveryEventController(eventService)
	jobCtrl := controllers.NewReplayJobController(jobService)
	reportCtrl := controllers.NewFailureReportController(reportService)
	policyCtrl := controllers.NewRetryPolicyController(policyService)
	sigCtrl := controllers.NewSignatureCheckController(sigService)

	appCtrl.RegisterRoutes(app)
	subCtrl.RegisterRoutes(app)
	eventCtrl.RegisterRoutes(app)
	jobCtrl.RegisterRoutes(app)
	reportCtrl.RegisterRoutes(app)
	policyCtrl.RegisterRoutes(app)
	sigCtrl.RegisterRoutes(app)
}
