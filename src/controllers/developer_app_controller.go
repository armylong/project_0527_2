package controllers

import (
	"strconv"
	"webhook-replay-api/src/dto"
	"webhook-replay-api/src/services"

	"github.com/gofiber/fiber/v2"
)

type DeveloperAppController struct {
	service *services.DeveloperAppService
}

func NewDeveloperAppController(service *services.DeveloperAppService) *DeveloperAppController {
	return &DeveloperAppController{service: service}
}

func (c *DeveloperAppController) RegisterRoutes(app *fiber.App) {
	apps := app.Group("/api/v1/apps")
	apps.Post("/", c.CreateApp)
	apps.Get("/", c.ListApps)
	apps.Get("/:id", c.GetApp)
	apps.Put("/:id", c.UpdateApp)
	apps.Delete("/:id", c.DeleteApp)
}

func (c *DeveloperAppController) CreateApp(ctx *fiber.Ctx) error {
	var req dto.CreateDeveloperAppRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid request body",
		})
	}

	resp, err := c.service.CreateApp(&req)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
	}

	return ctx.Status(201).JSON(dto.APIResponse{
		Success: true,
		Data:    resp,
	})
}

func (c *DeveloperAppController) GetApp(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid app ID",
		})
	}

	resp, err := c.service.GetApp(uint(id))
	if err != nil {
		return ctx.Status(404).JSON(dto.APIResponse{
			Success: false,
			Error:   "App not found",
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Data:    resp,
	})
}

func (c *DeveloperAppController) UpdateApp(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid app ID",
		})
	}

	var req dto.UpdateDeveloperAppRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid request body",
		})
	}

	resp, err := c.service.UpdateApp(uint(id), &req)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Data:    resp,
	})
}

func (c *DeveloperAppController) DeleteApp(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid app ID",
		})
	}

	if err := c.service.DeleteApp(uint(id)); err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Message: "App deleted successfully",
	})
}

func (c *DeveloperAppController) ListApps(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.Query("page_size", "10"))

	resp, err := c.service.ListApps(page, pageSize)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Data:    resp,
	})
}

type WebhookSubscriptionController struct {
	service *services.WebhookSubscriptionService
}

func NewWebhookSubscriptionController(service *services.WebhookSubscriptionService) *WebhookSubscriptionController {
	return &WebhookSubscriptionController{service: service}
}

func (c *WebhookSubscriptionController) RegisterRoutes(app *fiber.App) {
	subs := app.Group("/api/v1/subscriptions")
	subs.Post("/", c.CreateSubscription)
	subs.Get("/", c.ListSubscriptions)
	subs.Get("/:id", c.GetSubscription)
	subs.Put("/:id", c.UpdateSubscription)
	subs.Delete("/:id", c.DeleteSubscription)
	subs.Get("/app/:app_id", c.GetSubscriptionsByAppID)
}

func (c *WebhookSubscriptionController) CreateSubscription(ctx *fiber.Ctx) error {
	var req dto.CreateWebhookSubscriptionRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid request body",
		})
	}

	resp, err := c.service.CreateSubscription(&req)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
	}

	return ctx.Status(201).JSON(dto.APIResponse{
		Success: true,
		Data:    resp,
	})
}

func (c *WebhookSubscriptionController) GetSubscription(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid subscription ID",
		})
	}

	resp, err := c.service.GetSubscription(uint(id))
	if err != nil {
		return ctx.Status(404).JSON(dto.APIResponse{
			Success: false,
			Error:   "Subscription not found",
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Data:    resp,
	})
}

func (c *WebhookSubscriptionController) UpdateSubscription(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid subscription ID",
		})
	}

	var req dto.UpdateWebhookSubscriptionRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid request body",
		})
	}

	resp, err := c.service.UpdateSubscription(uint(id), &req)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Data:    resp,
	})
}

func (c *WebhookSubscriptionController) DeleteSubscription(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid subscription ID",
		})
	}

	if err := c.service.DeleteSubscription(uint(id)); err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Message: "Subscription deleted successfully",
	})
}

func (c *WebhookSubscriptionController) ListSubscriptions(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.Query("page_size", "10"))

	resp, err := c.service.ListSubscriptions(page, pageSize)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Data:    resp,
	})
}

func (c *WebhookSubscriptionController) GetSubscriptionsByAppID(ctx *fiber.Ctx) error {
	appID := ctx.Params("app_id")
	if appID == "" {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "App ID is required",
		})
	}

	resp, err := c.service.GetSubscriptionsByAppID(appID)
	if err != nil {
		return ctx.Status(404).JSON(dto.APIResponse{
			Success: false,
			Error:   "Subscriptions not found",
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Data:    resp,
	})
}
