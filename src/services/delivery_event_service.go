package services

import (
	"errors"
	"time"
	"webhook-replay-api/src/dto"
	"webhook-replay-api/src/models"
	"webhook-replay-api/src/repositories"
	"webhook-replay-api/src/utils"

	"gorm.io/gorm"
)

type DeliveryEventService struct {
	eventRepo    *repositories.DeliveryEventRepository
	signatureRepo *repositories.SignatureCheckRepository
	failureRepo  *repositories.FailureReasonRepository
	cooldownRepo *repositories.AppCooldownRepository
}

func NewDeliveryEventService(
	eventRepo *repositories.DeliveryEventRepository,
	signatureRepo *repositories.SignatureCheckRepository,
	failureRepo *repositories.FailureReasonRepository,
	cooldownRepo *repositories.AppCooldownRepository,
) *DeliveryEventService {
	return &DeliveryEventService{
		eventRepo:    eventRepo,
		signatureRepo: signatureRepo,
		failureRepo:  failureRepo,
		cooldownRepo: cooldownRepo,
	}
}

func (s *DeliveryEventService) CreateEvent(req *dto.CreateDeliveryEventRequest) (*dto.DeliveryEventResponse, error) {
	if req.AppID == "" {
		return nil, errors.New("app_id is required")
	}
	if req.EventType == "" {
		return nil, errors.New("event_type is required")
	}
	if req.TargetURL == "" {
		return nil, errors.New("target_url is required")
	}

	event := &models.DeliveryEvent{
		EventID:        utils.GenerateEventID(),
		SubscriptionID: req.SubscriptionID,
		AppID:          req.AppID,
		EventType:      req.EventType,
		TargetURL:      req.TargetURL,
		Payload:        req.Payload,
		Status:         "pending",
		RetryCount:     0,
		IsDelivered:    false,
	}

	sigCheck := &models.SignatureCheck{
		EventID:   event.EventID,
		Signature: req.Signature,
		Algorithm: "hmac-sha256",
		CheckedAt: time.Now(),
	}

	if req.Signature != "" {
		sub, err := repositories.NewWebhookSubscriptionRepository(s.eventRepo.GetDB()).GetBySubscriptionID(req.SubscriptionID)
		if err == nil && sub.SecretKey != "" {
			sigCheck.IsValid = utils.VerifySignature(req.Payload, req.Signature, sub.SecretKey)
		} else {
			sigCheck.IsValid = false
		}
	}

	if err := s.eventRepo.Create(event); err != nil {
		return nil, err
	}

	sigCheck.ID = event.SignatureCheckID
	s.signatureRepo.Create(sigCheck)
	event.SignatureCheckID = sigCheck.ID
	s.eventRepo.Update(event)

	return s.toResponse(event), nil
}

func (s *DeliveryEventService) GetEvent(id uint) (*dto.DeliveryEventResponse, error) {
	event, err := s.eventRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	return s.toResponse(event), nil
}

func (s *DeliveryEventService) GetEventByEventID(eventID string) (*dto.DeliveryEventResponse, error) {
	event, err := s.eventRepo.GetByEventID(eventID)
	if err != nil {
		return nil, err
	}
	return s.toResponse(event), nil
}

func (s *DeliveryEventService) UpdateEventStatus(eventID string, status string, httpStatusCode int, failureReasonID uint) error {
	event, err := s.eventRepo.GetByEventID(eventID)
	if err != nil {
		return err
	}

	event.Status = status
	event.HTTPStatusCode = httpStatusCode
	event.FailureReasonID = failureReasonID

	if status == "delivered" {
		event.IsDelivered = true
		now := time.Now()
		event.DeliveredAt = &now
	}

	if err := s.eventRepo.Update(event); err != nil {
		return err
	}

	if status == "failed" {
		s.updateCooldown(event.AppID, event.TargetURL)
	}

	return nil
}

func (s *DeliveryEventService) updateCooldown(appID, targetURL string) {
	cooldown, err := s.cooldownRepo.GetByAppIDAndTarget(appID, targetURL)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			cooldown = &models.AppCooldown{
				AppID:       appID,
				TargetURL:   targetURL,
				FailureCount: 1,
			}
			s.cooldownRepo.Create(cooldown)
		}
		return
	}

	cooldown.FailureCount++
	if cooldown.FailureCount >= 5 {
		cooldown.CoolingDown = true
		cooldownEnd := time.Now().Add(1 * time.Hour)
		cooldown.CooldownUntil = &cooldownEnd
	}
	s.cooldownRepo.Update(cooldown)
}

func (s *DeliveryEventService) IsInCooldown(appID, targetURL string) (bool, error) {
	return s.cooldownRepo.IsInCooldown(appID, targetURL)
}

func (s *DeliveryEventService) ListEvents(page, pageSize int) (*dto.PaginatedResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	events, total, err := s.eventRepo.List(page, pageSize)
	if err != nil {
		return nil, err
	}

	var responses []*dto.DeliveryEventResponse
	for _, event := range events {
		responses = append(responses, s.toResponse(&event))
	}

	return &dto.PaginatedResponse{
		TotalCount: int(total),
		Page:       page,
		PageSize:   pageSize,
		Data:       responses,
	}, nil
}

func (s *DeliveryEventService) GetEventsByAppID(appID string, page, pageSize int) (*dto.PaginatedResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	events, total, err := s.eventRepo.GetEventsByAppID(appID, page, pageSize)
	if err != nil {
		return nil, err
	}

	var responses []*dto.DeliveryEventResponse
	for _, event := range events {
		responses = append(responses, s.toResponse(&event))
	}

	return &dto.PaginatedResponse{
		TotalCount: int(total),
		Page:       page,
		PageSize:   pageSize,
		Data:       responses,
	}, nil
}

func (s *DeliveryEventService) GetFailedEvents(appID string, limit int) ([]dto.DeliveryEventResponse, error) {
	events, err := s.eventRepo.GetFailedEvents(appID, limit)
	if err != nil {
		return nil, err
	}

	var responses []dto.DeliveryEventResponse
	for _, event := range events {
		responses = append(responses, *s.toResponse(&event))
	}

	return responses, nil
}

func (s *DeliveryEventService) toResponse(event *models.DeliveryEvent) *dto.DeliveryEventResponse {
	return &dto.DeliveryEventResponse{
		ID:              event.ID,
		EventID:         event.EventID,
		SubscriptionID:  event.SubscriptionID,
		AppID:           event.AppID,
		EventType:       event.EventType,
		TargetURL:       event.TargetURL,
		Status:          event.Status,
		HTTPStatusCode:  event.HTTPStatusCode,
		FailureReasonID: event.FailureReasonID,
		RetryCount:      event.RetryCount,
		IsDelivered:     event.IsDelivered,
		DeliveredAt:     event.DeliveredAt,
		NextRetryAt:     event.NextRetryAt,
		CreatedAt:       event.CreatedAt,
		UpdatedAt:       event.UpdatedAt,
	}
}
