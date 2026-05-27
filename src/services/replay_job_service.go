package services

import (
	"errors"
	"time"
	"webhook-replay-api/src/dto"
	"webhook-replay-api/src/models"
	"webhook-replay-api/src/repositories"
	"webhook-replay-api/src/utils"
)

type ReplayJobService struct {
	jobRepo       *repositories.ReplayJobRepository
	eventRepo     *repositories.DeliveryEventRepository
	signatureRepo *repositories.SignatureCheckRepository
	appRepo       *repositories.DeveloperAppRepository
	cooldownRepo  *repositories.AppCooldownRepository
}

func NewReplayJobService(
	jobRepo *repositories.ReplayJobRepository,
	eventRepo *repositories.DeliveryEventRepository,
	signatureRepo *repositories.SignatureCheckRepository,
	appRepo *repositories.DeveloperAppRepository,
	cooldownRepo *repositories.AppCooldownRepository,
) *ReplayJobService {
	return &ReplayJobService{
		jobRepo:       jobRepo,
		eventRepo:     eventRepo,
		signatureRepo: signatureRepo,
		appRepo:       appRepo,
		cooldownRepo:  cooldownRepo,
	}
}

func (s *ReplayJobService) BuildReplayJobs(req *dto.CreateReplayJobRequest) (*dto.ReplayJobBuildResponse, error) {
	var jobs []models.ReplayJob

	if len(req.EventIDs) > 0 {
		for _, eventID := range req.EventIDs {
			event, err := s.eventRepo.GetByEventID(eventID)
			if err != nil {
				continue
			}

			if err := s.canReplayEvent(event); err != nil {
				continue
			}

			job := s.createReplayJob(event, req.Priority)
			jobs = append(jobs, *job)
		}
	} else {
		events, err := s.eventRepo.GetPendingRetryEvents()
		if err != nil {
			return nil, err
		}

		for _, event := range events {
			if s.canReplayEvent(&event) == nil {
				job := s.createReplayJob(&event, req.Priority)
				jobs = append(jobs, *job)
			}
		}
	}

	jobCount := len(jobs)
	eventCount := 0
	for _, job := range jobs {
		if err := s.jobRepo.Create(&job); err != nil {
			continue
		}
		eventCount++
	}

	var jobResponses []dto.ReplayJobResponse
	for _, job := range jobs {
		jobResponses = append(jobResponses, *s.toResponse(&job))
	}

	return &dto.ReplayJobBuildResponse{
		JobCount:   jobCount,
		EventCount: eventCount,
		Jobs:       jobResponses,
	}, nil
}

func (s *ReplayJobService) canReplayEvent(event *models.DeliveryEvent) error {
	if event.IsDelivered {
		return errors.New("event already delivered")
	}

	sigCheck, err := s.signatureRepo.GetByEventID(event.EventID)
	if err == nil && !sigCheck.IsValid {
		return errors.New("signature validation failed, cannot auto-replay")
	}

	inCooldown, err := s.cooldownRepo.IsInCooldown(event.AppID, event.TargetURL)
	if err == nil && inCooldown {
		return errors.New("target address is in cooldown period")
	}

	return nil
}

func (s *ReplayJobService) createReplayJob(event *models.DeliveryEvent, basePriority int) *models.ReplayJob {
	app, _ := s.appRepo.GetByAppID(event.AppID)
	customerLevel := 1
	if app != nil {
		customerLevel = app.CustomerLevel
	}

	failureDuration := time.Since(event.CreatedAt)
	priority := utils.CalculatePriority(event.EventType, failureDuration, customerLevel)
	if basePriority > 0 {
		priority = priority + basePriority
	}

	return &models.ReplayJob{
		JobID:       utils.GenerateJobID(),
		EventID:     event.EventID,
		AppID:       event.AppID,
		Priority:    priority,
		Status:      "pending",
		ScheduledAt: time.Now(),
	}
}

func (s *ReplayJobService) MarkResult(jobID string, req *dto.MarkReplayResultRequest) (*dto.ReplayJobResponse, error) {
	job, err := s.jobRepo.GetByJobID(jobID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	job.StartedAt = &now

	if req.Result == "success" {
		job.Status = "completed"
		job.Result = "success"
		job.CompletedAt = &now

		event, err := s.eventRepo.GetByEventID(job.EventID)
		if err == nil {
			event.IsDelivered = true
			event.Status = "delivered"
			event.DeliveredAt = &now
			event.RetryCount++
			s.eventRepo.Update(event)
		}
	} else if req.Result == "failed" {
		job.Status = "completed"
		job.Result = "failed"
		job.ErrorMessage = req.ErrorMessage
		job.CompletedAt = &now

		event, err := s.eventRepo.GetByEventID(job.EventID)
		if err == nil {
			event.RetryCount++
			event.Status = "failed"
			s.eventRepo.Update(event)
		}
	}

	if err := s.jobRepo.Update(job); err != nil {
		return nil, err
	}

	return s.toResponse(job), nil
}

func (s *ReplayJobService) GetJob(id uint) (*dto.ReplayJobResponse, error) {
	job, err := s.jobRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	return s.toResponse(job), nil
}

func (s *ReplayJobService) GetJobByJobID(jobID string) (*dto.ReplayJobResponse, error) {
	job, err := s.jobRepo.GetByJobID(jobID)
	if err != nil {
		return nil, err
	}
	return s.toResponse(job), nil
}

func (s *ReplayJobService) GetJobsByAppID(appID string, page, pageSize int) (*dto.PaginatedResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	jobs, total, err := s.jobRepo.GetByAppID(appID, page, pageSize)
	if err != nil {
		return nil, err
	}

	var responses []*dto.ReplayJobResponse
	for _, job := range jobs {
		responses = append(responses, s.toResponse(&job))
	}

	return &dto.PaginatedResponse{
		TotalCount: int(total),
		Page:       page,
		PageSize:   pageSize,
		Data:       responses,
	}, nil
}

func (s *ReplayJobService) ListJobs(page, pageSize int) (*dto.PaginatedResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	jobs, total, err := s.jobRepo.List(page, pageSize)
	if err != nil {
		return nil, err
	}

	var responses []*dto.ReplayJobResponse
	for _, job := range jobs {
		responses = append(responses, s.toResponse(&job))
	}

	return &dto.PaginatedResponse{
		TotalCount: int(total),
		Page:       page,
		PageSize:   pageSize,
		Data:       responses,
	}, nil
}

func (s *ReplayJobService) GetPendingJobs(limit int) ([]dto.ReplayJobResponse, error) {
	jobs, err := s.jobRepo.GetPendingJobs(limit)
	if err != nil {
		return nil, err
	}

	var responses []dto.ReplayJobResponse
	for _, job := range jobs {
		responses = append(responses, *s.toResponse(&job))
	}

	return responses, nil
}

func (s *ReplayJobService) toResponse(job *models.ReplayJob) *dto.ReplayJobResponse {
	return &dto.ReplayJobResponse{
		ID:           job.ID,
		JobID:        job.JobID,
		EventID:      job.EventID,
		AppID:        job.AppID,
		Priority:     job.Priority,
		Status:       job.Status,
		ScheduledAt:  job.ScheduledAt,
		StartedAt:    job.StartedAt,
		CompletedAt:  job.CompletedAt,
		Result:       job.Result,
		ErrorMessage: job.ErrorMessage,
		CreatedAt:    job.CreatedAt,
		UpdatedAt:    job.UpdatedAt,
	}
}
