package services

import (
	"webhook-replay-api/src/dto"
	"webhook-replay-api/src/models"
	"webhook-replay-api/src/repositories"
	"webhook-replay-api/src/utils"
)

type FailureReportService struct {
	eventRepo   *repositories.DeliveryEventRepository
	reasonRepo  *repositories.FailureReasonRepository
	reportRepo  *repositories.DeliveryReportRepository
	signatureRepo *repositories.SignatureCheckRepository
}

func NewFailureReportService(
	eventRepo *repositories.DeliveryEventRepository,
	reasonRepo *repositories.FailureReasonRepository,
	reportRepo *repositories.DeliveryReportRepository,
	signatureRepo *repositories.SignatureCheckRepository,
) *FailureReportService {
	return &FailureReportService{
		eventRepo:     eventRepo,
		reasonRepo:    reasonRepo,
		reportRepo:    reportRepo,
		signatureRepo: signatureRepo,
	}
}

func (s *FailureReportService) QueryFailures(req *dto.FailureReportQueryRequest) (*dto.FailureReportResponse, error) {
	page := req.Page
	pageSize := req.PageSize

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	events, total, err := s.eventRepo.GetEventsByAppID(req.AppID, page, pageSize)
	if err != nil {
		return nil, err
	}

	_ = total

	var failedEvents []models.DeliveryEvent
	for _, event := range events {
		if event.Status == "failed" {
			failedEvents = append(failedEvents, event)
		}
	}

	failureReasonCounts, err := s.reasonRepo.CountByReasonCode(req.AppID)
	if err != nil {
		failureReasonCounts = make(map[string]int)
	}

	var eventResponses []dto.DeliveryEventResponse
	for _, event := range failedEvents {
		eventResponses = append(eventResponses, *s.toEventResponse(&event))
	}

	return &dto.FailureReportResponse{
		TotalCount:     len(failedEvents),
		Page:           page,
		PageSize:       pageSize,
		FailureReasons: failureReasonCounts,
		Events:         eventResponses,
	}, nil
}

func (s *FailureReportService) GenerateDailyReport(appID, eventType, reportDate string) (*dto.DeliveryReportResponse, error) {
	totalEvents, _ := s.eventRepo.CountByStatus(appID, "")
	deliveredEvents, _ := s.eventRepo.CountByStatus(appID, "delivered")
	failedEvents, _ := s.eventRepo.CountByStatus(appID, "failed")
	pendingEvents, _ := s.eventRepo.CountByStatus(appID, "pending")

	report := &models.DeliveryReport{
		ReportID:       utils.GenerateReportID(),
		AppID:          appID,
		EventType:      eventType,
		TotalEvents:    int(totalEvents),
		DeliveredCount: int(deliveredEvents),
		FailedCount:    int(failedEvents),
		PendingCount:   int(pendingEvents),
		SuccessRate:    utils.CalculateSuccessRate(int(deliveredEvents), int(totalEvents)),
		ReportDate:     reportDate,
	}

	existing, err := s.reportRepo.GetByAppIDAndDate(appID, reportDate)
	if err == nil {
		existing.TotalEvents = report.TotalEvents
		existing.DeliveredCount = report.DeliveredCount
		existing.FailedCount = report.FailedCount
		existing.PendingCount = report.PendingCount
		existing.SuccessRate = report.SuccessRate
		s.reportRepo.Update(existing)
		return s.toReportResponse(existing), nil
	}

	if err := s.reportRepo.Create(report); err != nil {
		return nil, err
	}

	return s.toReportResponse(report), nil
}

func (s *FailureReportService) GetReports(appID string, page, pageSize int) (*dto.PaginatedResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	reports, total, err := s.reportRepo.GetByAppID(appID, page, pageSize)
	if err != nil {
		return nil, err
	}

	var responses []*dto.DeliveryReportResponse
	for _, report := range reports {
		responses = append(responses, s.toReportResponse(&report))
	}

	return &dto.PaginatedResponse{
		TotalCount: int(total),
		Page:       page,
		PageSize:   pageSize,
		Data:       responses,
	}, nil
}

func (s *FailureReportService) GetReportByID(id uint) (*dto.DeliveryReportResponse, error) {
	report, err := s.reportRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	return s.toReportResponse(report), nil
}

func (s *FailureReportService) toEventResponse(event *models.DeliveryEvent) *dto.DeliveryEventResponse {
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

func (s *FailureReportService) toReportResponse(report *models.DeliveryReport) *dto.DeliveryReportResponse {
	return &dto.DeliveryReportResponse{
		ID:             report.ID,
		ReportID:       report.ReportID,
		AppID:          report.AppID,
		EventType:      report.EventType,
		TotalEvents:    report.TotalEvents,
		DeliveredCount: report.DeliveredCount,
		FailedCount:    report.FailedCount,
		PendingCount:   report.PendingCount,
		SuccessRate:    report.SuccessRate,
		ReportDate:     report.ReportDate,
		CreatedAt:      report.CreatedAt,
	}
}

type RetryPolicyService struct {
	repo *repositories.RetryPolicyRepository
}

func NewRetryPolicyService(repo *repositories.RetryPolicyRepository) *RetryPolicyService {
	return &RetryPolicyService{repo: repo}
}

func (s *RetryPolicyService) CreatePolicy(policy *models.RetryPolicy) (*dto.RetryPolicyResponse, error) {
	if err := s.repo.Create(policy); err != nil {
		return nil, err
	}
	return s.toResponse(policy), nil
}

func (s *RetryPolicyService) GetPolicy(id uint) (*dto.RetryPolicyResponse, error) {
	policy, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	return s.toResponse(policy), nil
}

func (s *RetryPolicyService) GetPolicyByName(name string) (*dto.RetryPolicyResponse, error) {
	policy, err := s.repo.GetByPolicyName(name)
	if err != nil {
		return nil, err
	}
	return s.toResponse(policy), nil
}

func (s *RetryPolicyService) UpdatePolicy(id uint, policy *models.RetryPolicy) (*dto.RetryPolicyResponse, error) {
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	existing.PolicyName = policy.PolicyName
	existing.MaxRetries = policy.MaxRetries
	existing.RetryIntervalSec = policy.RetryIntervalSec
	existing.BackoffMultiplier = policy.BackoffMultiplier
	existing.MaxIntervalSec = policy.MaxIntervalSec
	existing.CooldownPeriodSec = policy.CooldownPeriodSec

	if err := s.repo.Update(existing); err != nil {
		return nil, err
	}

	return s.toResponse(existing), nil
}

func (s *RetryPolicyService) DeletePolicy(id uint) error {
	return s.repo.Delete(id)
}

func (s *RetryPolicyService) ListPolicies() ([]dto.RetryPolicyResponse, error) {
	policies, err := s.repo.List()
	if err != nil {
		return nil, err
	}

	var responses []dto.RetryPolicyResponse
	for _, policy := range policies {
		responses = append(responses, *s.toResponse(&policy))
	}

	return responses, nil
}

func (s *RetryPolicyService) toResponse(policy *models.RetryPolicy) *dto.RetryPolicyResponse {
	return &dto.RetryPolicyResponse{
		ID:                  policy.ID,
		PolicyName:          policy.PolicyName,
		MaxRetries:          policy.MaxRetries,
		RetryIntervalSec:    policy.RetryIntervalSec,
		BackoffMultiplier:   policy.BackoffMultiplier,
		MaxIntervalSec:      policy.MaxIntervalSec,
		CooldownPeriodSec:   policy.CooldownPeriodSec,
	}
}

type SignatureCheckService struct {
	repo *repositories.SignatureCheckRepository
}

func NewSignatureCheckService(repo *repositories.SignatureCheckRepository) *SignatureCheckService {
	return &SignatureCheckService{repo: repo}
}

func (s *SignatureCheckService) CreateSignatureCheck(check *models.SignatureCheck) (*dto.SignatureCheckResponse, error) {
	if err := s.repo.Create(check); err != nil {
		return nil, err
	}
	return s.toResponse(check), nil
}

func (s *SignatureCheckService) GetByEventID(eventID string) (*dto.SignatureCheckResponse, error) {
	check, err := s.repo.GetByEventID(eventID)
	if err != nil {
		return nil, err
	}
	return s.toResponse(check), nil
}

func (s *SignatureCheckService) List(page, pageSize int) (*dto.PaginatedResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	checks, total, err := s.repo.List(page, pageSize)
	if err != nil {
		return nil, err
	}

	var responses []*dto.SignatureCheckResponse
	for _, check := range checks {
		responses = append(responses, s.toResponse(&check))
	}

	return &dto.PaginatedResponse{
		TotalCount: int(total),
		Page:       page,
		PageSize:   pageSize,
		Data:       responses,
	}, nil
}

func (s *SignatureCheckService) toResponse(check *models.SignatureCheck) *dto.SignatureCheckResponse {
	return &dto.SignatureCheckResponse{
		ID:        check.ID,
		EventID:   check.EventID,
		IsValid:   check.IsValid,
		Algorithm: check.Algorithm,
		CheckedAt: check.CheckedAt,
	}
}
