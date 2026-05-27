package models

import (
	"time"
)

type DeveloperApp struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	AppID        string    `gorm:"uniqueIndex;size:64" json:"app_id"`
	Name         string    `gorm:"size:255" json:"name"`
	Description  string    `gorm:"size:500" json:"description"`
	AppKey       string    `gorm:"size:255" json:"app_key"`
	AppSecret    string    `gorm:"size:255" json:"app_secret,omitempty"`
	CustomerLevel int      `gorm:"default:1" json:"customer_level"`
	Status       string    `gorm:"size:20;default:active" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (DeveloperApp) TableName() string {
	return "developer_apps"
}

type WebhookSubscription struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	SubscriptionID string   `gorm:"uniqueIndex;size:64" json:"subscription_id"`
	AppID         string    `gorm:"size:64;index" json:"app_id"`
	EventType     string    `gorm:"size:100;index" json:"event_type"`
	TargetURL     string    `gorm:"size:500" json:"target_url"`
	SecretKey     string    `gorm:"size:255" json:"secret_key,omitempty"`
	IsActive      bool      `gorm:"default:true" json:"is_active"`
	RetryPolicyID uint      `json:"retry_policy_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (WebhookSubscription) TableName() string {
	return "webhook_subscriptions"
}

type DeliveryEvent struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	EventID         string    `gorm:"uniqueIndex;size:64" json:"event_id"`
	SubscriptionID  string    `gorm:"size:64;index" json:"subscription_id"`
	AppID           string    `gorm:"size:64;index" json:"app_id"`
	EventType       string    `gorm:"size:100;index" json:"event_type"`
	TargetURL       string    `gorm:"size:500" json:"target_url"`
	Payload         string    `gorm:"type:text" json:"payload"`
	Status          string    `gorm:"size:20;index;default:pending" json:"status"`
	HTTPStatusCode  int       `json:"http_status_code"`
	FailureReasonID uint      `json:"failure_reason_id"`
	SignatureCheckID uint     `json:"signature_check_id"`
	RetryCount      int       `gorm:"default:0" json:"retry_count"`
	IsDelivered     bool      `gorm:"default:false" json:"is_delivered"`
	DeliveredAt     *time.Time `json:"delivered_at"`
	NextRetryAt     *time.Time `json:"next_retry_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (DeliveryEvent) TableName() string {
	return "delivery_events"
}

type FailureReason struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ReasonCode  string    `gorm:"size:50;uniqueIndex" json:"reason_code"`
	Description string    `gorm:"size:500" json:"description"`
	Severity    string    `gorm:"size:20;default:medium" json:"severity"`
	CanRetry    bool      `gorm:"default:true" json:"can_retry"`
	CreatedAt   time.Time `json:"created_at"`
}

func (FailureReason) TableName() string {
	return "failure_reasons"
}

type ReplayJob struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	JobID          string    `gorm:"uniqueIndex;size:64" json:"job_id"`
	EventID        string    `gorm:"size:64;index" json:"event_id"`
	AppID          string    `gorm:"size:64;index" json:"app_id"`
	Priority       int       `gorm:"default:0" json:"priority"`
	Status         string    `gorm:"size:20;default:pending" json:"status"`
	ScheduledAt    time.Time `json:"scheduled_at"`
	StartedAt      *time.Time `json:"started_at"`
	CompletedAt    *time.Time `json:"completed_at"`
	Result         string    `gorm:"size:50" json:"result"`
	ErrorMessage   string    `gorm:"type:text" json:"error_message,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (ReplayJob) TableName() string {
	return "replay_jobs"
}

type SignatureCheck struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	EventID      string    `gorm:"size:64;index" json:"event_id"`
	IsValid      bool      `gorm:"default:false" json:"is_valid"`
	Signature    string    `gorm:"size:255" json:"signature"`
	Algorithm    string    `gorm:"size:20" json:"algorithm"`
	CheckedAt    time.Time `json:"checked_at"`
	CreatedAt    time.Time `json:"created_at"`
}

func (SignatureCheck) TableName() string {
	return "signature_checks"
}

type RetryPolicy struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	PolicyName        string    `gorm:"size:100" json:"policy_name"`
	MaxRetries        int       `gorm:"default:3" json:"max_retries"`
	RetryIntervalSec  int       `gorm:"default:60" json:"retry_interval_sec"`
	BackoffMultiplier float64   `gorm:"default:2.0" json:"backoff_multiplier"`
	MaxIntervalSec    int       `gorm:"default:3600" json:"max_interval_sec"`
	CooldownPeriodSec int       `gorm:"default:3600" json:"cooldown_period_sec"`
	CreatedAt         time.Time `json:"created_at"`
}

func (RetryPolicy) TableName() string {
	return "retry_policies"
}

type DeliveryReport struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	ReportID        string    `gorm:"uniqueIndex;size:64" json:"report_id"`
	AppID           string    `gorm:"size:64;index" json:"app_id"`
	EventType       string    `gorm:"size:100;index" json:"event_type"`
	TotalEvents     int       `gorm:"default:0" json:"total_events"`
	DeliveredCount  int       `gorm:"default:0" json:"delivered_count"`
	FailedCount     int       `gorm:"default:0" json:"failed_count"`
	PendingCount    int       `gorm:"default:0" json:"pending_count"`
	SuccessRate     float64   `gorm:"default:0" json:"success_rate"`
	ReportDate      string    `gorm:"size:10;index" json:"report_date"`
	CreatedAt       time.Time `json:"created_at"`
}

func (DeliveryReport) TableName() string {
	return "delivery_reports"
}

type AppCooldown struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	AppID        string    `gorm:"size:64;index" json:"app_id"`
	TargetURL    string    `gorm:"size:500" json:"target_url"`
	FailureCount int       `gorm:"default:0" json:"failure_count"`
	CoolingDown  bool      `gorm:"default:false" json:"cooling_down"`
	CooldownUntil *time.Time `json:"cooldown_until"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (AppCooldown) TableName() string {
	return "app_cooldowns"
}
