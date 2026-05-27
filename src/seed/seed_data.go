package seed

import (
	"time"
	"webhook-replay-api/src/models"
	"webhook-replay-api/src/repositories"
	"webhook-replay-api/src/utils"

	"gorm.io/gorm"
)

func InitializeSeedData(db *gorm.DB) {
	createRetryPolicies(db)
	createFailureReasons(db)
	createDeveloperApps(db)
	createWebhookSubscriptions(db)
	createDeliveryEvents(db)
	createReplayJobs(db)
	createDeliveryReports(db)
}

func createRetryPolicies(db *gorm.DB) {
	policies := []models.RetryPolicy{
		{
			PolicyName:        "default",
			MaxRetries:        3,
			RetryIntervalSec:  60,
			BackoffMultiplier: 2.0,
			MaxIntervalSec:    3600,
			CooldownPeriodSec: 3600,
		},
		{
			PolicyName:        "aggressive",
			MaxRetries:        5,
			RetryIntervalSec:  30,
			BackoffMultiplier: 1.5,
			MaxIntervalSec:    1800,
			CooldownPeriodSec: 1800,
		},
		{
			PolicyName:        "conservative",
			MaxRetries:        2,
			RetryIntervalSec:  120,
			BackoffMultiplier: 3.0,
			MaxIntervalSec:    7200,
			CooldownPeriodSec: 7200,
		},
	}

	for _, policy := range policies {
		db.FirstOrCreate(&policy, models.RetryPolicy{PolicyName: policy.PolicyName})
	}
}

func createFailureReasons(db *gorm.DB) {
	reasons := []models.FailureReason{
		{
			ReasonCode:  "NETWORK_ERROR",
			Description: "Network connection failed",
			Severity:    "high",
			CanRetry:    true,
		},
		{
			ReasonCode:  "TIMEOUT",
			Description: "Request timeout",
			Severity:    "high",
			CanRetry:    true,
		},
		{
			ReasonCode:  "SERVER_ERROR",
			Description: "Server returned 5xx error",
			Severity:    "high",
			CanRetry:    true,
		},
		{
			ReasonCode:  "CLIENT_ERROR",
			Description: "Server returned 4xx error",
			Severity:    "medium",
			CanRetry:    false,
		},
		{
			ReasonCode:  "INVALID_SIGNATURE",
			Description: "Signature validation failed",
			Severity:    "high",
			CanRetry:    false,
		},
		{
			ReasonCode:  "SSL_ERROR",
			Description: "SSL certificate error",
			Severity:    "high",
			CanRetry:    true,
		},
		{
			ReasonCode:  "DNS_ERROR",
			Description: "DNS resolution failed",
			Severity:    "medium",
			CanRetry:    true,
		},
		{
			ReasonCode:  "RATE_LIMIT",
			Description: "Rate limit exceeded",
			Severity:    "low",
			CanRetry:    true,
		},
		{
			ReasonCode:  "BAD_RESPONSE",
			Description: "Invalid response format",
			Severity:    "medium",
			CanRetry:    true,
		},
		{
			ReasonCode:  "UNKNOWN",
			Description: "Unknown error",
			Severity:    "low",
			CanRetry:    true,
		},
	}

	for _, reason := range reasons {
		db.FirstOrCreate(&reason, models.FailureReason{ReasonCode: reason.ReasonCode})
	}
}

func createDeveloperApps(db *gorm.DB) {
	apps := []models.DeveloperApp{
		{
			AppID:         "app_a1b2c3d4",
			Name:          "E-Commerce Platform",
			Description:   "Main e-commerce platform webhook handler",
			AppKey:        "key_ecommerce_001",
			AppSecret:     "secret_ecommerce_001",
			CustomerLevel: 3,
			Status:        "active",
		},
		{
			AppID:         "app_e5f6g7h8",
			Name:          "Payment Gateway",
			Description:   "Payment processing webhook handler",
			AppKey:        "key_payment_001",
			AppSecret:     "secret_payment_001",
			CustomerLevel: 3,
			Status:        "active",
		},
		{
			AppID:         "app_i9j0k1l2",
			Name:          "CRM System",
			Description:   "CRM webhook integration",
			AppKey:        "key_crm_001",
			AppSecret:     "secret_crm_001",
			CustomerLevel: 2,
			Status:        "active",
		},
		{
			AppID:         "app_m3n4o5p6",
			Name:          "Inventory Management",
			Description:   "Inventory webhook handler",
			AppKey:        "key_inventory_001",
			AppSecret:     "secret_inventory_001",
			CustomerLevel: 2,
			Status:        "active",
		},
		{
			AppID:         "app_q7r8s9t0",
			Name:          "Marketing Automation",
			Description:   "Marketing webhook integration",
			AppKey:        "key_marketing_001",
			AppSecret:     "secret_marketing_001",
			CustomerLevel: 1,
			Status:        "active",
		},
		{
			AppID:         "app_u1v2w3x4",
			Name:          "Analytics Platform",
			Description:   "Analytics data webhook handler",
			AppKey:        "key_analytics_001",
			AppSecret:     "secret_analytics_001",
			CustomerLevel: 1,
			Status:        "inactive",
		},
		{
			AppID:         "app_y5z6a7b8",
			Name:          "Support Desk",
			Description:   "Support ticket webhook handler",
			AppKey:        "key_support_001",
			AppSecret:     "secret_support_001",
			CustomerLevel: 2,
			Status:        "active",
		},
		{
			AppID:         "app_c9d0e1f2",
			Name:          "Shipping Integration",
			Description:   "Shipping status webhook handler",
			AppKey:        "key_shipping_001",
			AppSecret:     "secret_shipping_001",
			CustomerLevel: 1,
			Status:        "active",
		},
	}

	for i := range apps {
		apps[i].CreatedAt = time.Now().Add(-time.Duration(i*24) * time.Hour)
		apps[i].UpdatedAt = time.Now().Add(-time.Duration(i*12) * time.Hour)
		db.FirstOrCreate(&apps[i], models.DeveloperApp{AppID: apps[i].AppID})
	}
}

func createWebhookSubscriptions(db *gorm.DB) {
	subs := []models.WebhookSubscription{
		{
			SubscriptionID: "sub_order_001",
			AppID:          "app_a1b2c3d4",
			EventType:      "order.created",
			TargetURL:      "https://ecommerce.example.com/webhooks/order",
			SecretKey:      "whsec_order_001",
			IsActive:       true,
			RetryPolicyID:  1,
		},
		{
			SubscriptionID: "sub_order_002",
			AppID:          "app_a1b2c3d4",
			EventType:      "order.updated",
			TargetURL:      "https://ecommerce.example.com/webhooks/order",
			SecretKey:      "whsec_order_001",
			IsActive:       true,
			RetryPolicyID:  1,
		},
		{
			SubscriptionID: "sub_payment_001",
			AppID:          "app_e5f6g7h8",
			EventType:      "payment.success",
			TargetURL:      "https://payment.example.com/webhooks/payment",
			SecretKey:      "whsec_payment_001",
			IsActive:       true,
			RetryPolicyID:  2,
		},
		{
			SubscriptionID: "sub_payment_002",
			AppID:          "app_e5f6g7h8",
			EventType:      "payment.failed",
			TargetURL:      "https://payment.example.com/webhooks/payment",
			SecretKey:      "whsec_payment_001",
			IsActive:       true,
			RetryPolicyID:  2,
		},
		{
			SubscriptionID: "sub_crm_001",
			AppID:          "app_i9j0k1l2",
			EventType:      "customer.created",
			TargetURL:      "https://crm.example.com/webhooks/customer",
			SecretKey:      "whsec_crm_001",
			IsActive:       true,
			RetryPolicyID:  1,
		},
		{
			SubscriptionID: "sub_inventory_001",
			AppID:          "app_m3n4o5p6",
			EventType:      "inventory.low",
			TargetURL:      "https://inventory.example.com/webhooks/inventory",
			SecretKey:      "whsec_inventory_001",
			IsActive:       true,
			RetryPolicyID:  3,
		},
		{
			SubscriptionID: "sub_marketing_001",
			AppID:          "app_q7r8s9t0",
			EventType:      "campaign.sent",
			TargetURL:      "https://marketing.example.com/webhooks/campaign",
			SecretKey:      "whsec_marketing_001",
			IsActive:       false,
			RetryPolicyID:  1,
		},
		{
			SubscriptionID: "sub_support_001",
			AppID:          "app_y5z6a7b8",
			EventType:      "ticket.created",
			TargetURL:      "https://support.example.com/webhooks/ticket",
			SecretKey:      "whsec_support_001",
			IsActive:       true,
			RetryPolicyID:  1,
		},
	}

	for i := range subs {
		subs[i].CreatedAt = time.Now().Add(-time.Duration(i*12) * time.Hour)
		subs[i].UpdatedAt = time.Now().Add(-time.Duration(i*6) * time.Hour)
		db.FirstOrCreate(&subs[i], models.WebhookSubscription{SubscriptionID: subs[i].SubscriptionID})
	}
}

func createDeliveryEvents(db *gorm.DB) {
	eventTypes := []string{"order.created", "order.updated", "payment.success", "payment.failed", "customer.created", "inventory.low", "ticket.created"}
	appIDs := []string{"app_a1b2c3d4", "app_e5f6g7h8", "app_i9j0k1l2", "app_m3n4o5p6", "app_y5z6a7b8"}
	targetURLs := []string{
		"https://ecommerce.example.com/webhooks/order",
		"https://payment.example.com/webhooks/payment",
		"https://crm.example.com/webhooks/customer",
		"https://inventory.example.com/webhooks/inventory",
		"https://support.example.com/webhooks/ticket",
	}

	events := []models.DeliveryEvent{}

	for i := 0; i < 20; i++ {
		event := models.DeliveryEvent{
			EventID:        utils.GenerateEventID(),
			SubscriptionID: "sub_order_001",
			AppID:          appIDs[i%len(appIDs)],
			EventType:      eventTypes[i%len(eventTypes)],
			TargetURL:      targetURLs[i%len(targetURLs)],
			Payload:        `{"event_id": "evt_` + utils.GenerateUUID()[:8] + `", "data": {"id": ` + string(rune(i+48)) + `}}`,
			Status:         "pending",
			HTTPStatusCode: 0,
			RetryCount:     0,
			IsDelivered:    false,
		}

		switch i % 5 {
		case 0:
			event.Status = "delivered"
			event.IsDelivered = true
			event.HTTPStatusCode = 200
			deliveredAt := time.Now().Add(-time.Duration(i) * time.Hour)
			event.DeliveredAt = &deliveredAt
		case 1:
			event.Status = "failed"
			event.HTTPStatusCode = 500
			event.FailureReasonID = 3
		case 2:
			event.Status = "failed"
			event.HTTPStatusCode = 503
			event.FailureReasonID = 1
		case 3:
			event.Status = "failed"
			event.HTTPStatusCode = 401
			event.FailureReasonID = 5
		case 4:
			event.Status = "pending"
			event.HTTPStatusCode = 0
		}

		event.CreatedAt = time.Now().Add(-time.Duration(i*2) * time.Hour)
		event.UpdatedAt = time.Now().Add(-time.Duration(i) * time.Hour)
		events = append(events, event)
	}

	for _, event := range events {
		db.FirstOrCreate(&event, models.DeliveryEvent{EventID: event.EventID})
	}
}

func createReplayJobs(db *gorm.DB) {
	events := []models.DeliveryEvent{}
	db.Where("status = ? AND is_delivered = ?", "failed", false).Find(&events)

	appRepo := repositories.NewDeveloperAppRepository(db)

	for i, event := range events {
		if i >= 5 {
			break
		}

		app, _ := appRepo.GetByAppID(event.AppID)
		customerLevel := 1
		if app != nil {
			customerLevel = app.CustomerLevel
		}

		job := models.ReplayJob{
			JobID:       utils.GenerateJobID(),
			EventID:     event.EventID,
			AppID:       event.AppID,
			Priority:    10 + customerLevel*5,
			Status:      "pending",
			ScheduledAt: time.Now().Add(time.Duration(i) * time.Hour),
		}

		if i%2 == 0 {
			job.Status = "completed"
			job.Result = "success"
			completedAt := time.Now().Add(-time.Duration(i) * time.Hour)
			job.CompletedAt = &completedAt
		}

		job.CreatedAt = time.Now().Add(-time.Duration(i) * time.Hour)
		job.UpdatedAt = time.Now().Add(-time.Duration(i/2) * time.Hour)

		db.FirstOrCreate(&job, models.ReplayJob{JobID: job.JobID})
	}
}

func createDeliveryReports(db *gorm.DB) {
	appIDs := []string{"app_a1b2c3d4", "app_e5f6g7h8", "app_i9j0k1l2", "app_m3n4o5p6", "app_q7r8s9t0"}

	for i := 0; i < 5; i++ {
		report := models.DeliveryReport{
			ReportID:       utils.GenerateReportID(),
			AppID:          appIDs[i],
			EventType:      "all",
			TotalEvents:    100 + i*50,
			DeliveredCount: 70 + i*20,
			FailedCount:    20 + i*10,
			PendingCount:   10 + i*5,
			SuccessRate:    float64(70 + i*5),
			ReportDate:     time.Now().Add(-time.Duration(i) * 24 * time.Hour).Format("2006-01-02"),
		}

		report.CreatedAt = time.Now().Add(-time.Duration(i) * 24 * time.Hour)
		db.FirstOrCreate(&report, models.DeliveryReport{AppID: appIDs[i], ReportDate: report.ReportDate})
	}
}
