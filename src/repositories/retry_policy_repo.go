package repositories

import (
	"webhook-replay-api/src/models"

	"gorm.io/gorm"
)

type RetryPolicyRepository struct {
	db *gorm.DB
}

func NewRetryPolicyRepository(db *gorm.DB) *RetryPolicyRepository {
	return &RetryPolicyRepository{db: db}
}

func (r *RetryPolicyRepository) Create(policy *models.RetryPolicy) error {
	return r.db.Create(policy).Error
}

func (r *RetryPolicyRepository) GetByID(id uint) (*models.RetryPolicy, error) {
	var policy models.RetryPolicy
	err := r.db.First(&policy, id).Error
	if err != nil {
		return nil, err
	}
	return &policy, nil
}

func (r *RetryPolicyRepository) GetByPolicyName(name string) (*models.RetryPolicy, error) {
	var policy models.RetryPolicy
	err := r.db.Where("policy_name = ?", name).First(&policy).Error
	if err != nil {
		return nil, err
	}
	return &policy, nil
}

func (r *RetryPolicyRepository) Update(policy *models.RetryPolicy) error {
	return r.db.Save(policy).Error
}

func (r *RetryPolicyRepository) Delete(id uint) error {
	return r.db.Delete(&models.RetryPolicy{}, id).Error
}

func (r *RetryPolicyRepository) List() ([]models.RetryPolicy, error) {
	var policies []models.RetryPolicy
	err := r.db.Find(&policies).Error
	return policies, err
}

type DeliveryReportRepository struct {
	db *gorm.DB
}

func NewDeliveryReportRepository(db *gorm.DB) *DeliveryReportRepository {
	return &DeliveryReportRepository{db: db}
}

func (r *DeliveryReportRepository) Create(report *models.DeliveryReport) error {
	return r.db.Create(report).Error
}

func (r *DeliveryReportRepository) GetByID(id uint) (*models.DeliveryReport, error) {
	var report models.DeliveryReport
	err := r.db.First(&report, id).Error
	if err != nil {
		return nil, err
	}
	return &report, nil
}

func (r *DeliveryReportRepository) GetByReportID(reportID string) (*models.DeliveryReport, error) {
	var report models.DeliveryReport
	err := r.db.Where("report_id = ?", reportID).First(&report).Error
	if err != nil {
		return nil, err
	}
	return &report, nil
}

func (r *DeliveryReportRepository) GetByAppIDAndDate(appID, reportDate string) (*models.DeliveryReport, error) {
	var report models.DeliveryReport
	err := r.db.Where("app_id = ? AND report_date = ?", appID, reportDate).First(&report).Error
	if err != nil {
		return nil, err
	}
	return &report, nil
}

func (r *DeliveryReportRepository) Update(report *models.DeliveryReport) error {
	return r.db.Save(report).Error
}

func (r *DeliveryReportRepository) Delete(id uint) error {
	return r.db.Delete(&models.DeliveryReport{}, id).Error
}

func (r *DeliveryReportRepository) GetByAppID(appID string, page, pageSize int) ([]models.DeliveryReport, int64, error) {
	var reports []models.DeliveryReport
	var total int64

	r.db.Model(&models.DeliveryReport{}).Where("app_id = ?", appID).Count(&total)
	offset := (page - 1) * pageSize
	err := r.db.Where("app_id = ?", appID).Offset(offset).Limit(pageSize).Order("report_date DESC").Find(&reports).Error
	return reports, total, err
}

func (r *DeliveryReportRepository) List(page, pageSize int) ([]models.DeliveryReport, int64, error) {
	var reports []models.DeliveryReport
	var total int64

	r.db.Model(&models.DeliveryReport{}).Count(&total)
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Order("report_date DESC").Find(&reports).Error
	return reports, total, err
}

type AppCooldownRepository struct {
	db *gorm.DB
}

func NewAppCooldownRepository(db *gorm.DB) *AppCooldownRepository {
	return &AppCooldownRepository{db: db}
}

func (r *AppCooldownRepository) Create(cooldown *models.AppCooldown) error {
	return r.db.Create(cooldown).Error
}

func (r *AppCooldownRepository) GetByAppIDAndTarget(appID, targetURL string) (*models.AppCooldown, error) {
	var cooldown models.AppCooldown
	err := r.db.Where("app_id = ? AND target_url = ?", appID, targetURL).First(&cooldown).Error
	if err != nil {
		return nil, err
	}
	return &cooldown, nil
}

func (r *AppCooldownRepository) Update(cooldown *models.AppCooldown) error {
	return r.db.Save(cooldown).Error
}

func (r *AppCooldownRepository) GetActiveCooldowns() ([]models.AppCooldown, error) {
	var cooldowns []models.AppCooldown
	err := r.db.Where("cooling_down = ?", true).Find(&cooldowns).Error
	return cooldowns, err
}

func (r *AppCooldownRepository) IsInCooldown(appID, targetURL string) (bool, error) {
	var cooldown models.AppCooldown
	err := r.db.Where("app_id = ? AND target_url = ? AND cooling_down = ?", appID, targetURL, true).First(&cooldown).Error
	if err != nil {
		return false, nil
	}
	return true, nil
}
