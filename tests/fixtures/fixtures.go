package testfixtures

import (
	"time"
	"webhook-replay-api/src/models"
	"webhook-replay-api/src/utils"
)

func GetSampleDeveloperApp() *models.DeveloperApp {
	return &models.DeveloperApp{
		AppID:         "app_test123",
		Name:          "Test Application",
		Description:   "Test description",
		AppKey:        "test_key",
		AppSecret:     "test_secret",
		CustomerLevel: 1,
		Status:        "active",
	}
}

func GetSampleWebhookSubscription() *models.WebhookSubscription {
	return &models.WebhookSubscription{
		SubscriptionID: "sub_test123",
		AppID:          "app_test123",
		EventType:      "order.created",
		TargetURL:      "https://example.com/webhook",
		SecretKey:      "test_secret_key",
		IsActive:       true,
		RetryPolicyID:  1,
	}
}

func GetSampleDeliveryEvent() *models.DeliveryEvent {
	return &models.DeliveryEvent{
		EventID:        utils.GenerateEventID(),
		SubscriptionID: "sub_test123",
		AppID:          "app_test123",
		EventType:      "order.created",
		TargetURL:      "https://example.com/webhook",
		Payload:        `{"order_id": "12345"}`,
		Status:         "pending",
		RetryCount:     0,
		IsDelivered:    false,
	}
}

func GetSampleFailedDeliveryEvent() *models.DeliveryEvent {
	event := GetSampleDeliveryEvent()
	event.Status = "failed"
	event.HTTPStatusCode = 500
	event.FailureReasonID = 3
	return event
}

func GetSampleReplayJob() *models.ReplayJob {
	return &models.ReplayJob{
		JobID:       utils.GenerateJobID(),
		EventID:     "evt_test123",
		AppID:       "app_test123",
		Priority:    10,
		Status:      "pending",
		ScheduledAt: time.Now(),
	}
}

func GetSampleRetryPolicy() *models.RetryPolicy {
	return &models.RetryPolicy{
		PolicyName:        "test_policy",
		MaxRetries:        3,
		RetryIntervalSec:  60,
		BackoffMultiplier: 2.0,
		MaxIntervalSec:    3600,
		CooldownPeriodSec: 3600,
	}
}

func GetSampleFailureReason() *models.FailureReason {
	return &models.FailureReason{
		ReasonCode:  "TEST_ERROR",
		Description: "Test error for unit testing",
		Severity:    "low",
		CanRetry:    true,
	}
}

func GetSampleSignatureCheck() *models.SignatureCheck {
	return &models.SignatureCheck{
		EventID:   "evt_test123",
		IsValid:   true,
		Signature: "test_signature",
		Algorithm: "hmac-sha256",
	}
}

func GetSampleDeliveryReport() *models.DeliveryReport {
	return &models.DeliveryReport{
		ReportID:       utils.GenerateReportID(),
		AppID:          "app_test123",
		EventType:      "all",
		TotalEvents:    100,
		DeliveredCount: 80,
		FailedCount:    15,
		PendingCount:   5,
		SuccessRate:    80.0,
		ReportDate:     "2024-01-01",
	}
}
