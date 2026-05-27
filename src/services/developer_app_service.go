package services

import (
	"errors"
	"webhook-replay-api/src/dto"
	"webhook-replay-api/src/models"
	"webhook-replay-api/src/repositories"
	"webhook-replay-api/src/utils"
)

type DeveloperAppService struct {
	repo *repositories.DeveloperAppRepository
}

func NewDeveloperAppService(repo *repositories.DeveloperAppRepository) *DeveloperAppService {
	return &DeveloperAppService{repo: repo}
}

func (s *DeveloperAppService) CreateApp(req *dto.CreateDeveloperAppRequest) (*dto.DeveloperAppResponse, error) {
	if req.Name == "" {
		return nil, errors.New("app name is required")
	}
	if req.AppKey == "" {
		return nil, errors.New("app key is required")
	}

	app := &models.DeveloperApp{
		AppID:        utils.GenerateAppID(),
		Name:         req.Name,
		Description:  req.Description,
		AppKey:       req.AppKey,
		AppSecret:    req.AppSecret,
		CustomerLevel: req.CustomerLevel,
		Status:       "active",
	}

	if err := s.repo.Create(app); err != nil {
		return nil, err
	}

	return s.toResponse(app), nil
}

func (s *DeveloperAppService) GetApp(id uint) (*dto.DeveloperAppResponse, error) {
	app, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	return s.toResponse(app), nil
}

func (s *DeveloperAppService) GetAppByAppID(appID string) (*dto.DeveloperAppResponse, error) {
	app, err := s.repo.GetByAppID(appID)
	if err != nil {
		return nil, err
	}
	return s.toResponse(app), nil
}

func (s *DeveloperAppService) UpdateApp(id uint, req *dto.UpdateDeveloperAppRequest) (*dto.DeveloperAppResponse, error) {
	app, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		app.Name = req.Name
	}
	if req.Description != "" {
		app.Description = req.Description
	}
	if req.CustomerLevel > 0 {
		app.CustomerLevel = req.CustomerLevel
	}
	if req.Status != "" {
		app.Status = req.Status
	}

	if err := s.repo.Update(app); err != nil {
		return nil, err
	}

	return s.toResponse(app), nil
}

func (s *DeveloperAppService) DeleteApp(id uint) error {
	return s.repo.Delete(id)
}

func (s *DeveloperAppService) ListApps(page, pageSize int) (*dto.PaginatedResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	apps, total, err := s.repo.List(page, pageSize)
	if err != nil {
		return nil, err
	}

	var responses []*dto.DeveloperAppResponse
	for _, app := range apps {
		responses = append(responses, s.toResponse(&app))
	}

	return &dto.PaginatedResponse{
		TotalCount: int(total),
		Page:       page,
		PageSize:   pageSize,
		Data:       responses,
	}, nil
}

func (s *DeveloperAppService) toResponse(app *models.DeveloperApp) *dto.DeveloperAppResponse {
	return &dto.DeveloperAppResponse{
		ID:            app.ID,
		AppID:         app.AppID,
		Name:          app.Name,
		Description:   app.Description,
		CustomerLevel: app.CustomerLevel,
		Status:        app.Status,
		CreatedAt:     app.CreatedAt,
		UpdatedAt:     app.UpdatedAt,
	}
}

type WebhookSubscriptionService struct {
	repo *repositories.WebhookSubscriptionRepository
}

func NewWebhookSubscriptionService(repo *repositories.WebhookSubscriptionRepository) *WebhookSubscriptionService {
	return &WebhookSubscriptionService{repo: repo}
}

func (s *WebhookSubscriptionService) CreateSubscription(req *dto.CreateWebhookSubscriptionRequest) (*dto.WebhookSubscriptionResponse, error) {
	if req.AppID == "" {
		return nil, errors.New("app_id is required")
	}
	if req.EventType == "" {
		return nil, errors.New("event_type is required")
	}
	if req.TargetURL == "" {
		return nil, errors.New("target_url is required")
	}

	sub := &models.WebhookSubscription{
		SubscriptionID: utils.GenerateSubscriptionID(),
		AppID:          req.AppID,
		EventType:      req.EventType,
		TargetURL:      req.TargetURL,
		SecretKey:      req.SecretKey,
		IsActive:       true,
		RetryPolicyID:  req.RetryPolicyID,
	}

	if err := s.repo.Create(sub); err != nil {
		return nil, err
	}

	return s.toResponse(sub), nil
}

func (s *WebhookSubscriptionService) GetSubscription(id uint) (*dto.WebhookSubscriptionResponse, error) {
	sub, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	return s.toResponse(sub), nil
}

func (s *WebhookSubscriptionService) GetSubscriptionBySubscriptionID(subscriptionID string) (*dto.WebhookSubscriptionResponse, error) {
	sub, err := s.repo.GetBySubscriptionID(subscriptionID)
	if err != nil {
		return nil, err
	}
	return s.toResponse(sub), nil
}

func (s *WebhookSubscriptionService) GetSubscriptionsByAppID(appID string) ([]dto.WebhookSubscriptionResponse, error) {
	subs, err := s.repo.GetByAppID(appID)
	if err != nil {
		return nil, err
	}

	var responses []dto.WebhookSubscriptionResponse
	for _, sub := range subs {
		responses = append(responses, *s.toResponse(&sub))
	}

	return responses, nil
}

func (s *WebhookSubscriptionService) UpdateSubscription(id uint, req *dto.UpdateWebhookSubscriptionRequest) (*dto.WebhookSubscriptionResponse, error) {
	sub, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.EventType != "" {
		sub.EventType = req.EventType
	}
	if req.TargetURL != "" {
		sub.TargetURL = req.TargetURL
	}
	if req.SecretKey != "" {
		sub.SecretKey = req.SecretKey
	}
	sub.IsActive = req.IsActive

	if err := s.repo.Update(sub); err != nil {
		return nil, err
	}

	return s.toResponse(sub), nil
}

func (s *WebhookSubscriptionService) DeleteSubscription(id uint) error {
	return s.repo.Delete(id)
}

func (s *WebhookSubscriptionService) ListSubscriptions(page, pageSize int) (*dto.PaginatedResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	subs, total, err := s.repo.List(page, pageSize)
	if err != nil {
		return nil, err
	}

	var responses []*dto.WebhookSubscriptionResponse
	for _, sub := range subs {
		responses = append(responses, s.toResponse(&sub))
	}

	return &dto.PaginatedResponse{
		TotalCount: int(total),
		Page:       page,
		PageSize:   pageSize,
		Data:       responses,
	}, nil
}

func (s *WebhookSubscriptionService) toResponse(sub *models.WebhookSubscription) *dto.WebhookSubscriptionResponse {
	return &dto.WebhookSubscriptionResponse{
		ID:             sub.ID,
		SubscriptionID: sub.SubscriptionID,
		AppID:          sub.AppID,
		EventType:      sub.EventType,
		TargetURL:      sub.TargetURL,
		IsActive:       sub.IsActive,
		RetryPolicyID:  sub.RetryPolicyID,
		CreatedAt:      sub.CreatedAt,
		UpdatedAt:      sub.UpdatedAt,
	}
}
