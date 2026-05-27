package controllers

import (
	"strconv"
	"webhook-replay-api/src/dto"
	"webhook-replay-api/src/models"
	"webhook-replay-api/src/services"

	"github.com/gofiber/fiber/v2"
)

type RetryPolicyController struct {
	service *services.RetryPolicyService
}

func NewRetryPolicyController(service *services.RetryPolicyService) *RetryPolicyController {
	return &RetryPolicyController{service: service}
}

func (c *RetryPolicyController) RegisterRoutes(app *fiber.App) {
	policies := app.Group("/api/v1/retry-policies")
	policies.Post("/", c.CreatePolicy)
	policies.Get("/", c.ListPolicies)
	policies.Get("/:id", c.GetPolicy)
	policies.Put("/:id", c.UpdatePolicy)
	policies.Delete("/:id", c.DeletePolicy)
}

func (c *RetryPolicyController) CreatePolicy(ctx *fiber.Ctx) error {
	var policy models.RetryPolicy
	if err := ctx.BodyParser(&policy); err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid request body",
		})
	}

	resp, err := c.service.CreatePolicy(&policy)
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

func (c *RetryPolicyController) GetPolicy(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid policy ID",
		})
	}

	resp, err := c.service.GetPolicy(uint(id))
	if err != nil {
		return ctx.Status(404).JSON(dto.APIResponse{
			Success: false,
			Error:   "Policy not found",
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Data:    resp,
	})
}

func (c *RetryPolicyController) UpdatePolicy(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid policy ID",
		})
	}

	var policy models.RetryPolicy
	if err := ctx.BodyParser(&policy); err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid request body",
		})
	}

	resp, err := c.service.UpdatePolicy(uint(id), &policy)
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

func (c *RetryPolicyController) DeletePolicy(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid policy ID",
		})
	}

	if err := c.service.DeletePolicy(uint(id)); err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   err.Error(),
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Message: "Policy deleted successfully",
	})
}

func (c *RetryPolicyController) ListPolicies(ctx *fiber.Ctx) error {
	resp, err := c.service.ListPolicies()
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

type SignatureCheckController struct {
	service *services.SignatureCheckService
}

func NewSignatureCheckController(service *services.SignatureCheckService) *SignatureCheckController {
	return &SignatureCheckController{service: service}
}

func (c *SignatureCheckController) RegisterRoutes(app *fiber.App) {
	sigs := app.Group("/api/v1/signature-checks")
	sigs.Get("/", c.List)
	sigs.Get("/event/:event_id", c.GetByEventID)
}

func (c *SignatureCheckController) List(ctx *fiber.Ctx) error {
	page := getIntQuery(ctx, "page", 1)
	pageSize := getIntQuery(ctx, "page_size", 10)

	resp, err := c.service.List(page, pageSize)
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

func (c *SignatureCheckController) GetByEventID(ctx *fiber.Ctx) error {
	eventID := ctx.Params("event_id")
	if eventID == "" {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Event ID is required",
		})
	}

	resp, err := c.service.GetByEventID(eventID)
	if err != nil {
		return ctx.Status(404).JSON(dto.APIResponse{
			Success: false,
			Error:   "Signature check not found",
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Data:    resp,
	})
}
