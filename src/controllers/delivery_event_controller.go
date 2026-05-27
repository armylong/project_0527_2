package controllers

import (
	"strconv"
	"webhook-replay-api/src/dto"
	"webhook-replay-api/src/services"

	"github.com/gofiber/fiber/v2"
)

type DeliveryEventController struct {
	service *services.DeliveryEventService
}

func NewDeliveryEventController(service *services.DeliveryEventService) *DeliveryEventController {
	return &DeliveryEventController{service: service}
}

func (c *DeliveryEventController) RegisterRoutes(app *fiber.App) {
	events := app.Group("/api/v1/events")
	events.Post("/", c.CreateEvent)
	events.Get("/", c.ListEvents)
	events.Get("/:id", c.GetEvent)
	events.Get("/app/:app_id", c.GetEventsByAppID)
	events.Get("/failed/:app_id", c.GetFailedEvents)
}

func (c *DeliveryEventController) CreateEvent(ctx *fiber.Ctx) error {
	var req dto.CreateDeliveryEventRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid request body",
		})
	}

	resp, err := c.service.CreateEvent(&req)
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

func (c *DeliveryEventController) GetEvent(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid event ID",
		})
	}

	resp, err := c.service.GetEvent(uint(id))
	if err != nil {
		return ctx.Status(404).JSON(dto.APIResponse{
			Success: false,
			Error:   "Event not found",
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Data:    resp,
	})
}

func (c *DeliveryEventController) ListEvents(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.Query("page_size", "10"))

	resp, err := c.service.ListEvents(page, pageSize)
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

func (c *DeliveryEventController) GetEventsByAppID(ctx *fiber.Ctx) error {
	appID := ctx.Params("app_id")
	if appID == "" {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "App ID is required",
		})
	}

	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.Query("page_size", "10"))

	resp, err := c.service.GetEventsByAppID(appID, page, pageSize)
	if err != nil {
		return ctx.Status(404).JSON(dto.APIResponse{
			Success: false,
			Error:   "Events not found",
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Data:    resp,
	})
}

func (c *DeliveryEventController) GetFailedEvents(ctx *fiber.Ctx) error {
	appID := ctx.Params("app_id")
	if appID == "" {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "App ID is required",
		})
	}

	limit, _ := strconv.Atoi(ctx.Query("limit", "50"))

	resp, err := c.service.GetFailedEvents(appID, limit)
	if err != nil {
		return ctx.Status(404).JSON(dto.APIResponse{
			Success: false,
			Error:   "Failed events not found",
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Data:    resp,
	})
}

type ReplayJobController struct {
	service *services.ReplayJobService
}

func NewReplayJobController(service *services.ReplayJobService) *ReplayJobController {
	return &ReplayJobController{service: service}
}

func (c *ReplayJobController) RegisterRoutes(app *fiber.App) {
	replay := app.Group("/api/v1/replay")
	replay.Post("/jobs/build", c.BuildReplayJobs)
	replay.Post("/jobs/:job_id/mark-result", c.MarkResult)
	replay.Get("/jobs", c.ListJobs)
	replay.Get("/jobs/:id", c.GetJob)
	replay.Get("/jobs/app/:app_id", c.GetJobsByAppID)
}

func (c *ReplayJobController) BuildReplayJobs(ctx *fiber.Ctx) error {
	var req dto.CreateReplayJobRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid request body",
		})
	}

	resp, err := c.service.BuildReplayJobs(&req)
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

func (c *ReplayJobController) MarkResult(ctx *fiber.Ctx) error {
	jobID := ctx.Params("job_id")
	if jobID == "" {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Job ID is required",
		})
	}

	var req dto.MarkReplayResultRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid request body",
		})
	}

	resp, err := c.service.MarkResult(jobID, &req)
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

func (c *ReplayJobController) GetJob(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid job ID",
		})
	}

	resp, err := c.service.GetJob(uint(id))
	if err != nil {
		return ctx.Status(404).JSON(dto.APIResponse{
			Success: false,
			Error:   "Job not found",
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Data:    resp,
	})
}

func (c *ReplayJobController) ListJobs(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.Query("page_size", "10"))

	resp, err := c.service.ListJobs(page, pageSize)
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

func (c *ReplayJobController) GetJobsByAppID(ctx *fiber.Ctx) error {
	appID := ctx.Params("app_id")
	if appID == "" {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "App ID is required",
		})
	}

	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.Query("page_size", "10"))

	resp, err := c.service.GetJobsByAppID(appID, page, pageSize)
	if err != nil {
		return ctx.Status(404).JSON(dto.APIResponse{
			Success: false,
			Error:   "Jobs not found",
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Data:    resp,
	})
}

type FailureReportController struct {
	service *services.FailureReportService
}

func NewFailureReportController(service *services.FailureReportService) *FailureReportController {
	return &FailureReportController{service: service}
}

func (c *FailureReportController) RegisterRoutes(app *fiber.App) {
	reports := app.Group("/api/v1/reports")
	reports.Get("/failures", c.QueryFailures)
	reports.Get("/daily", c.GenerateDailyReport)
	reports.Get("/", c.ListReports)
	reports.Get("/:id", c.GetReport)
}

func (c *FailureReportController) QueryFailures(ctx *fiber.Ctx) error {
	req := dto.FailureReportQueryRequest{
		AppID:     ctx.Query("app_id"),
		EventType: ctx.Query("event_type"),
		StartDate: ctx.Query("start_date"),
		EndDate:   ctx.Query("end_date"),
		Page:      getIntQuery(ctx, "page", 1),
		PageSize:  getIntQuery(ctx, "page_size", 10),
	}

	resp, err := c.service.QueryFailures(&req)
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

func (c *FailureReportController) GenerateDailyReport(ctx *fiber.Ctx) error {
	appID := ctx.Query("app_id")
	eventType := ctx.Query("event_type", "")
	reportDate := ctx.Query("report_date")

	if appID == "" {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "App ID is required",
		})
	}

	resp, err := c.service.GenerateDailyReport(appID, eventType, reportDate)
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

func (c *FailureReportController) ListReports(ctx *fiber.Ctx) error {
	appID := ctx.Query("app_id")
	page := getIntQuery(ctx, "page", 1)
	pageSize := getIntQuery(ctx, "page_size", 10)

	resp, err := c.service.GetReports(appID, page, pageSize)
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

func (c *FailureReportController) GetReport(ctx *fiber.Ctx) error {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 32)
	if err != nil {
		return ctx.Status(400).JSON(dto.APIResponse{
			Success: false,
			Error:   "Invalid report ID",
		})
	}

	resp, err := c.service.GetReportByID(uint(id))
	if err != nil {
		return ctx.Status(404).JSON(dto.APIResponse{
			Success: false,
			Error:   "Report not found",
		})
	}

	return ctx.JSON(dto.APIResponse{
		Success: true,
		Data:    resp,
	})
}

func getIntQuery(ctx *fiber.Ctx, key string, defaultValue int) int {
	value, err := strconv.Atoi(ctx.Query(key))
	if err != nil {
		return defaultValue
	}
	return value
}
