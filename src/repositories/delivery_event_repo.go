package repositories

import (
	"time"
	"webhook-replay-api/src/models"

	"gorm.io/gorm"
)

type DeliveryEventRepository struct {
	db *gorm.DB
}

func NewDeliveryEventRepository(db *gorm.DB) *DeliveryEventRepository {
	return &DeliveryEventRepository{db: db}
}

func (r *DeliveryEventRepository) GetDB() *gorm.DB {
	return r.db
}

func (r *DeliveryEventRepository) Create(event *models.DeliveryEvent) error {
	return r.db.Create(event).Error
}

func (r *DeliveryEventRepository) GetByID(id uint) (*models.DeliveryEvent, error) {
	var event models.DeliveryEvent
	err := r.db.First(&event, id).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *DeliveryEventRepository) GetByEventID(eventID string) (*models.DeliveryEvent, error) {
	var event models.DeliveryEvent
	err := r.db.Where("event_id = ?", eventID).First(&event).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *DeliveryEventRepository) Update(event *models.DeliveryEvent) error {
	return r.db.Save(event).Error
}

func (r *DeliveryEventRepository) Delete(id uint) error {
	return r.db.Delete(&models.DeliveryEvent{}, id).Error
}

func (r *DeliveryEventRepository) GetFailedEvents(appID string, limit int) ([]models.DeliveryEvent, error) {
	var events []models.DeliveryEvent
	err := r.db.Where("app_id = ? AND status = ? AND is_delivered = ?", appID, "failed", false).
		Order("created_at ASC").Limit(limit).Find(&events).Error
	return events, err
}

func (r *DeliveryEventRepository) GetPendingRetryEvents() ([]models.DeliveryEvent, error) {
	var events []models.DeliveryEvent
	err := r.db.Where("status = ? AND next_retry_at <= ? AND is_delivered = ?", "pending", time.Now(), false).
		Order("created_at ASC").Find(&events).Error
	return events, err
}

func (r *DeliveryEventRepository) GetFailedEventsWithSignatureValid(appID string) ([]models.DeliveryEvent, error) {
	var events []models.DeliveryEvent
	err := r.db.Joins("LEFT JOIN signature_checks ON signature_checks.event_id = delivery_events.event_id").
		Where("delivery_events.app_id = ? AND delivery_events.status = ? AND delivery_events.is_delivered = ? AND (signature_checks.is_valid = ? OR signature_checks.id IS NULL)", appID, "failed", false, true).
		Order("delivery_events.created_at ASC").
		Find(&events).Error
	return events, err
}

func (r *DeliveryEventRepository) GetEventsByAppID(appID string, page, pageSize int) ([]models.DeliveryEvent, int64, error) {
	var events []models.DeliveryEvent
	var total int64

	r.db.Model(&models.DeliveryEvent{}).Where("app_id = ?", appID).Count(&total)
	offset := (page - 1) * pageSize
	err := r.db.Where("app_id = ?", appID).Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&events).Error
	return events, total, err
}

func (r *DeliveryEventRepository) CountByStatus(appID, status string) (int64, error) {
	var count int64
	err := r.db.Model(&models.DeliveryEvent{}).Where("app_id = ? AND status = ?", appID, status).Count(&count).Error
	return count, err
}

func (r *DeliveryEventRepository) List(page, pageSize int) ([]models.DeliveryEvent, int64, error) {
	var events []models.DeliveryEvent
	var total int64

	r.db.Model(&models.DeliveryEvent{}).Count(&total)
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&events).Error
	return events, total, err
}

type FailureReasonRepository struct {
	db *gorm.DB
}

func NewFailureReasonRepository(db *gorm.DB) *FailureReasonRepository {
	return &FailureReasonRepository{db: db}
}

func (r *FailureReasonRepository) Create(reason *models.FailureReason) error {
	return r.db.Create(reason).Error
}

func (r *FailureReasonRepository) GetByID(id uint) (*models.FailureReason, error) {
	var reason models.FailureReason
	err := r.db.First(&reason, id).Error
	if err != nil {
		return nil, err
	}
	return &reason, nil
}

func (r *FailureReasonRepository) GetByReasonCode(code string) (*models.FailureReason, error) {
	var reason models.FailureReason
	err := r.db.Where("reason_code = ?", code).First(&reason).Error
	if err != nil {
		return nil, err
	}
	return &reason, nil
}

func (r *FailureReasonRepository) List() ([]models.FailureReason, error) {
	var reasons []models.FailureReason
	err := r.db.Find(&reasons).Error
	return reasons, err
}

func (r *FailureReasonRepository) CountByReasonCode(appID string) (map[string]int, error) {
	type Result struct {
		ReasonCode string
		Count      int
	}
	var results []Result

	err := r.db.Model(&models.DeliveryEvent{}).
		Select("failure_reasons.reason_code, COUNT(*) as count").
		Joins("JOIN failure_reasons ON delivery_events.failure_reason_id = failure_reasons.id").
		Where("delivery_events.app_id = ? AND delivery_events.status = ?", appID, "failed").
		Group("failure_reasons.reason_code").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	countMap := make(map[string]int)
	for _, r := range results {
		countMap[r.ReasonCode] = r.Count
	}
	return countMap, nil
}
