package dto

import "time"

type CreateDeveloperAppRequest struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	AppKey        string `json:"app_key"`
	AppSecret     string `json:"app_secret"`
	CustomerLevel int    `json:"customer_level"`
}

type UpdateDeveloperAppRequest struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	CustomerLevel int    `json:"customer_level"`
	Status        string `json:"status"`
}

type DeveloperAppResponse struct {
	ID            uint      `json:"id"`
	AppID         string    `json:"app_id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	CustomerLevel int       `json:"customer_level"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CreateWebhookSubscriptionRequest struct {
	AppID        string `json:"app_id"`
	EventType    string `json:"event_type"`
	TargetURL    string `json:"target_url"`
	SecretKey    string `json:"secret_key"`
	RetryPolicyID uint  `json:"retry_policy_id"`
}

type UpdateWebhookSubscriptionRequest struct {
	EventType string `json:"event_type"`
	TargetURL string `json:"target_url"`
	SecretKey string `json:"secret_key"`
	IsActive  bool   `json:"is_active"`
}

type WebhookSubscriptionResponse struct {
	ID              uint      `json:"id"`
	SubscriptionID  string    `json:"subscription_id"`
	AppID           string    `json:"app_id"`
	EventType       string    `json:"event_type"`
	TargetURL       string    `json:"target_url"`
	IsActive        bool      `json:"is_active"`
	RetryPolicyID   uint      `json:"retry_policy_id"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type CreateDeliveryEventRequest struct {
	SubscriptionID string `json:"subscription_id"`
	AppID          string `json:"app_id"`
	EventType      string `json:"event_type"`
	TargetURL      string `json:"target_url"`
	Payload        string `json:"payload"`
	Signature      string `json:"signature"`
}

type DeliveryEventResponse struct {
	ID              uint       `json:"id"`
	EventID         string     `json:"event_id"`
	SubscriptionID  string     `json:"subscription_id"`
	AppID           string     `json:"app_id"`
	EventType       string     `json:"event_type"`
	TargetURL       string     `json:"target_url"`
	Status          string     `json:"status"`
	HTTPStatusCode  int        `json:"http_status_code"`
	FailureReasonID uint       `json:"failure_reason_id"`
	RetryCount      int        `json:"retry_count"`
	IsDelivered     bool       `json:"is_delivered"`
	DeliveredAt     *time.Time `json:"delivered_at"`
	NextRetryAt     *time.Time `json:"next_retry_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type FailureReasonResponse struct {
	ID          uint      `json:"id"`
	ReasonCode  string    `json:"reason_code"`
	Description string    `json:"description"`
	Severity    string    `json:"severity"`
	CanRetry    bool      `json:"can_retry"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateReplayJobRequest struct {
	EventIDs []string `json:"event_ids"`
	Priority int      `json:"priority"`
}

type ReplayJobResponse struct {
	ID           uint       `json:"id"`
	JobID        string     `json:"job_id"`
	EventID      string     `json:"event_id"`
	AppID        string     `json:"app_id"`
	Priority     int        `json:"priority"`
	Status       string     `json:"status"`
	ScheduledAt  time.Time  `json:"scheduled_at"`
	StartedAt    *time.Time `json:"started_at"`
	CompletedAt  *time.Time `json:"completed_at"`
	Result       string     `json:"result"`
	ErrorMessage string     `json:"error_message,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type MarkReplayResultRequest struct {
	Result       string `json:"result"`
	ErrorMessage string `json:"error_message"`
}

type ReplayJobBuildResponse struct {
	JobCount   int                   `json:"job_count"`
	EventCount int                   `json:"event_count"`
	Jobs       []ReplayJobResponse   `json:"jobs"`
}

type DeliveryReportResponse struct {
	ID            uint      `json:"id"`
	ReportID      string    `json:"report_id"`
	AppID         string    `json:"app_id"`
	EventType     string    `json:"event_type"`
	TotalEvents   int       `json:"total_events"`
	DeliveredCount int      `json:"delivered_count"`
	FailedCount   int       `json:"failed_count"`
	PendingCount  int       `json:"pending_count"`
	SuccessRate   float64   `json:"success_rate"`
	ReportDate    string    `json:"report_date"`
	CreatedAt     time.Time `json:"created_at"`
}

type FailureReportQueryRequest struct {
	AppID      string `query:"app_id"`
	EventType  string `query:"event_type"`
	StartDate  string `query:"start_date"`
	EndDate    string `query:"end_date"`
	Page       int    `query:"page"`
	PageSize   int    `query:"page_size"`
}

type FailureReportResponse struct {
	TotalCount    int                       `json:"total_count"`
	Page          int                       `json:"page"`
	PageSize      int                       `json:"page_size"`
	FailureReasons map[string]int          `json:"failure_reasons"`
	Events        []DeliveryEventResponse   `json:"events"`
}

type SignatureCheckResponse struct {
	ID        uint      `json:"id"`
	EventID   string    `json:"event_id"`
	IsValid   bool      `json:"is_valid"`
	Algorithm string    `json:"algorithm"`
	CheckedAt time.Time `json:"checked_at"`
}

type RetryPolicyResponse struct {
	ID                  uint    `json:"id"`
	PolicyName          string  `json:"policy_name"`
	MaxRetries          int     `json:"max_retries"`
	RetryIntervalSec    int     `json:"retry_interval_sec"`
	BackoffMultiplier   float64 `json:"backoff_multiplier"`
	MaxIntervalSec      int     `json:"max_interval_sec"`
	CooldownPeriodSec   int     `json:"cooldown_period_sec"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

type PaginatedResponse struct {
	TotalCount int         `json:"total_count"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	Data       interface{} `json:"data"`
}
