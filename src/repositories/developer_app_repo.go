package repositories

import (
	"webhook-replay-api/src/models"

	"gorm.io/gorm"
)

type DeveloperAppRepository struct {
	db *gorm.DB
}

func NewDeveloperAppRepository(db *gorm.DB) *DeveloperAppRepository {
	return &DeveloperAppRepository{db: db}
}

func (r *DeveloperAppRepository) GetDB() *gorm.DB {
	return r.db
}

func (r *DeveloperAppRepository) Create(app *models.DeveloperApp) error {
	return r.db.Create(app).Error
}

func (r *DeveloperAppRepository) GetByID(id uint) (*models.DeveloperApp, error) {
	var app models.DeveloperApp
	err := r.db.First(&app, id).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *DeveloperAppRepository) GetByAppID(appID string) (*models.DeveloperApp, error) {
	var app models.DeveloperApp
	err := r.db.Where("app_id = ?", appID).First(&app).Error
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *DeveloperAppRepository) Update(app *models.DeveloperApp) error {
	return r.db.Save(app).Error
}

func (r *DeveloperAppRepository) Delete(id uint) error {
	return r.db.Delete(&models.DeveloperApp{}, id).Error
}

func (r *DeveloperAppRepository) List(page, pageSize int) ([]models.DeveloperApp, int64, error) {
	var apps []models.DeveloperApp
	var total int64

	r.db.Model(&models.DeveloperApp{}).Count(&total)
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&apps).Error
	return apps, total, err
}

type WebhookSubscriptionRepository struct {
	db *gorm.DB
}

func NewWebhookSubscriptionRepository(db *gorm.DB) *WebhookSubscriptionRepository {
	return &WebhookSubscriptionRepository{db: db}
}

func (r *WebhookSubscriptionRepository) Create(sub *models.WebhookSubscription) error {
	return r.db.Create(sub).Error
}

func (r *WebhookSubscriptionRepository) GetByID(id uint) (*models.WebhookSubscription, error) {
	var sub models.WebhookSubscription
	err := r.db.First(&sub, id).Error
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *WebhookSubscriptionRepository) GetBySubscriptionID(subscriptionID string) (*models.WebhookSubscription, error) {
	var sub models.WebhookSubscription
	err := r.db.Where("subscription_id = ?", subscriptionID).First(&sub).Error
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *WebhookSubscriptionRepository) GetByAppID(appID string) ([]models.WebhookSubscription, error) {
	var subs []models.WebhookSubscription
	err := r.db.Where("app_id = ?", appID).Find(&subs).Error
	return subs, err
}

func (r *WebhookSubscriptionRepository) GetActiveByEventType(eventType string) ([]models.WebhookSubscription, error) {
	var subs []models.WebhookSubscription
	err := r.db.Where("event_type = ? AND is_active = ?", eventType, true).Find(&subs).Error
	return subs, err
}

func (r *WebhookSubscriptionRepository) Update(sub *models.WebhookSubscription) error {
	return r.db.Save(sub).Error
}

func (r *WebhookSubscriptionRepository) Delete(id uint) error {
	return r.db.Delete(&models.WebhookSubscription{}, id).Error
}

func (r *WebhookSubscriptionRepository) List(page, pageSize int) ([]models.WebhookSubscription, int64, error) {
	var subs []models.WebhookSubscription
	var total int64

	r.db.Model(&models.WebhookSubscription{}).Count(&total)
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&subs).Error
	return subs, total, err
}
