package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateUUID(t *testing.T) {
	uuid1 := GenerateUUID()
	uuid2 := GenerateUUID()

	assert.NotEqual(t, uuid1, uuid2, "UUIDs should be unique")
	assert.NotEmpty(t, uuid1, "UUID should not be empty")
}

func TestGenerateAppID(t *testing.T) {
	appID := GenerateAppID()

	assert.Contains(t, appID, "app_", "AppID should start with 'app_'")
	assert.GreaterOrEqual(t, len(appID), 12, "AppID should be at least 12 characters")
}

func TestGenerateSubscriptionID(t *testing.T) {
	subID := GenerateSubscriptionID()

	assert.Contains(t, subID, "sub_", "SubscriptionID should start with 'sub_'")
}

func TestGenerateEventID(t *testing.T) {
	eventID := GenerateEventID()

	assert.Contains(t, eventID, "evt_", "EventID should start with 'evt_'")
}

func TestGenerateJobID(t *testing.T) {
	jobID := GenerateJobID()

	assert.Contains(t, jobID, "job_", "JobID should start with 'job_'")
}

func TestComputeHMAC256(t *testing.T) {
	payload := `{"test":"data"}`
	secret := "test_secret"

	signature := ComputeHMAC256(payload, secret)

	assert.NotEmpty(t, signature, "Signature should not be empty")
	assert.Len(t, signature, 64, "HMAC-SHA256 should be 64 hex characters")
}

func TestVerifySignature(t *testing.T) {
	payload := `{"test":"data"}`
	secret := "test_secret"

	signature := ComputeHMAC256(payload, secret)

	assert.True(t, VerifySignature(payload, signature, secret), "Valid signature should pass verification")
	assert.False(t, VerifySignature(payload, "invalid_signature", secret), "Invalid signature should fail verification")
}

func TestCalculateBackoff(t *testing.T) {
	baseInterval := 60
	multiplier := 2.0
	maxInterval := 3600

	duration1 := CalculateBackoff(0, baseInterval, multiplier, maxInterval)
	duration2 := CalculateBackoff(1, baseInterval, multiplier, maxInterval)
	duration3 := CalculateBackoff(5, baseInterval, multiplier, maxInterval)

	assert.Equal(t, int(duration1.Seconds()), 60, "First retry should be 60 seconds")
	assert.Equal(t, int(duration2.Seconds()), 120, "Second retry should be 120 seconds")
	assert.Equal(t, int(duration3.Seconds()), maxInterval, "Retry should be capped at max interval")
}

func TestCalculatePriority(t *testing.T) {
	tests := []struct {
		eventType       string
		failureDuration int
		customerLevel   int
		minPriority     int
	}{
		{"payment.success", 0, 1, 30},
		{"order.created", 0, 1, 20},
		{"payment.failed", 25, 3, 60},
		{"default_event", 0, 1, 10},
	}

	for _, tt := range tests {
		priority := CalculatePriority(tt.eventType, durationFromHours(tt.failureDuration), tt.customerLevel)
		assert.GreaterOrEqual(t, priority, tt.minPriority, "Priority should be at least minimum for event type")
	}
}

func durationFromHours(hours int) duration {
	return duration(hours) * time.Hour
}

type duration time.Duration

func (d duration) Hours() float64 {
	return time.Duration(d).Hours()
}

func TestGetCurrentDate(t *testing.T) {
	date := GetCurrentDate()

	assert.NotEmpty(t, date, "Date should not be empty")
	assert.Len(t, date, 10, "Date should be 10 characters (YYYY-MM-DD)")
}

func TestCalculateSuccessRate(t *testing.T) {
	assert.Equal(t, 100.0, CalculateSuccessRate(10, 10), "All delivered should be 100%")
	assert.Equal(t, 0.0, CalculateSuccessRate(0, 10), "None delivered should be 0%")
	assert.Equal(t, 50.0, CalculateSuccessRate(5, 10), "Half delivered should be 50%")
	assert.Equal(t, 0.0, CalculateSuccessRate(0, 0), "Zero total should return 0%")
}
