package repositories

import (
	"webhook-replay-api/src/models"

	"gorm.io/gorm"
)

type ReplayJobRepository struct {
	db *gorm.DB
}

func NewReplayJobRepository(db *gorm.DB) *ReplayJobRepository {
	return &ReplayJobRepository{db: db}
}

func (r *ReplayJobRepository) Create(job *models.ReplayJob) error {
	return r.db.Create(job).Error
}

func (r *ReplayJobRepository) GetByID(id uint) (*models.ReplayJob, error) {
	var job models.ReplayJob
	err := r.db.First(&job, id).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *ReplayJobRepository) GetByJobID(jobID string) (*models.ReplayJob, error) {
	var job models.ReplayJob
	err := r.db.Where("job_id = ?", jobID).First(&job).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *ReplayJobRepository) GetByEventID(eventID string) ([]models.ReplayJob, error) {
	var jobs []models.ReplayJob
	err := r.db.Where("event_id = ?", eventID).Find(&jobs).Error
	return jobs, err
}

func (r *ReplayJobRepository) Update(job *models.ReplayJob) error {
	return r.db.Save(job).Error
}

func (r *ReplayJobRepository) Delete(id uint) error {
	return r.db.Delete(&models.ReplayJob{}, id).Error
}

func (r *ReplayJobRepository) GetPendingJobs(limit int) ([]models.ReplayJob, error) {
	var jobs []models.ReplayJob
	err := r.db.Where("status = ?", "pending").
		Order("priority DESC, scheduled_at ASC").
		Limit(limit).
		Find(&jobs).Error
	return jobs, err
}

func (r *ReplayJobRepository) GetByAppID(appID string, page, pageSize int) ([]models.ReplayJob, int64, error) {
	var jobs []models.ReplayJob
	var total int64

	r.db.Model(&models.ReplayJob{}).Where("app_id = ?", appID).Count(&total)
	offset := (page - 1) * pageSize
	err := r.db.Where("app_id = ?", appID).Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&jobs).Error
	return jobs, total, err
}

func (r *ReplayJobRepository) List(page, pageSize int) ([]models.ReplayJob, int64, error) {
	var jobs []models.ReplayJob
	var total int64

	r.db.Model(&models.ReplayJob{}).Count(&total)
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Order("priority DESC, created_at DESC").Find(&jobs).Error
	return jobs, total, err
}

func (r *ReplayJobRepository) GetJobsByStatus(status string, limit int) ([]models.ReplayJob, error) {
	var jobs []models.ReplayJob
	err := r.db.Where("status = ?", status).Order("created_at DESC").Limit(limit).Find(&jobs).Error
	return jobs, err
}

type SignatureCheckRepository struct {
	db *gorm.DB
}

func NewSignatureCheckRepository(db *gorm.DB) *SignatureCheckRepository {
	return &SignatureCheckRepository{db: db}
}

func (r *SignatureCheckRepository) Create(check *models.SignatureCheck) error {
	return r.db.Create(check).Error
}

func (r *SignatureCheckRepository) GetByID(id uint) (*models.SignatureCheck, error) {
	var check models.SignatureCheck
	err := r.db.First(&check, id).Error
	if err != nil {
		return nil, err
	}
	return &check, nil
}

func (r *SignatureCheckRepository) GetByEventID(eventID string) (*models.SignatureCheck, error) {
	var check models.SignatureCheck
	err := r.db.Where("event_id = ?", eventID).First(&check).Error
	if err != nil {
		return nil, err
	}
	return &check, nil
}

func (r *SignatureCheckRepository) List(page, pageSize int) ([]models.SignatureCheck, int64, error) {
	var checks []models.SignatureCheck
	var total int64

	r.db.Model(&models.SignatureCheck{}).Count(&total)
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Order("checked_at DESC").Find(&checks).Error
	return checks, total, err
}

func (r *SignatureCheckRepository) GetFailedSignatureChecks(appID string) ([]models.SignatureCheck, error) {
	var checks []models.SignatureCheck
	err := r.db.Joins("JOIN delivery_events ON delivery_events.event_id = signature_checks.event_id").
		Where("delivery_events.app_id = ? AND signature_checks.is_valid = ?", appID, false).
		Find(&checks).Error
	return checks, err
}
