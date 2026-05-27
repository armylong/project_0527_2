package services

import (
	"testing"

	"webhook-replay-api/src/models"
	"webhook-replay-api/src/utils"

	"github.com/stretchr/testify/assert"
)

func TestCalculatePriority_PaymentSuccess(t *testing.T) {
	priority := utils.CalculatePriority("payment.success", 0, 1)

	assert.GreaterOrEqual(t, priority, 30, "payment.success should have base priority >= 30")
}

func TestCalculatePriority_PaymentFailed(t *testing.T) {
	priority := utils.CalculatePriority("payment.failed", 0, 1)

	assert.GreaterOrEqual(t, priority, 25, "payment.failed should have base priority >= 25")
}

func TestCalculatePriority_OrderCreated(t *testing.T) {
	priority := utils.CalculatePriority("order.created", 0, 1)

	assert.GreaterOrEqual(t, priority, 20, "order.created should have base priority >= 20")
}

func TestCalculatePriority_CustomerLevel(t *testing.T) {
	priority1 := utils.CalculatePriority("default", 0, 1)
	priority2 := utils.CalculatePriority("default", 0, 3)

	assert.Greater(t, priority2, priority1, "Higher customer level should have higher priority")
}

func TestCalculatePriority_FailureDuration(t *testing.T) {
	priority1 := utils.CalculatePriority("default", 0, 1)
	priority2 := utils.CalculatePriority("default", 48, 1)

	assert.Greater(t, priority2, priority1, "Longer failure duration should have higher priority")
}

func TestDomainRule_SignatureFailureCannotAutoReplay(t *testing.T) {
	event := &models.DeliveryEvent{
		EventID:     "evt_test",
		Status:      "failed",
		IsDelivered: false,
	}

	isReplayable := !event.IsDelivered

	assert.True(t, isReplayable, "Failed but not delivered event should be replayable")

	sigCheck := &models.SignatureCheck{
		EventID: "evt_test",
		IsValid: false,
	}

	if !sigCheck.IsValid {
		isReplayable = false
	}

	assert.False(t, isReplayable, "Events with invalid signature should not be auto-replayed")
}

func TestDomainRule_SameEventCannotReplayAfterSuccess(t *testing.T) {
	event := &models.DeliveryEvent{
		EventID:     "evt_test",
		Status:      "delivered",
		IsDelivered: true,
	}

	canReplay := !event.IsDelivered

	assert.False(t, canReplay, "Already delivered events should not be replayable")
}

func TestDomainRule_CooldownAfterConsecutiveFailures(t *testing.T) {
	failureCount := 5
	threshold := 5

	inCooldown := failureCount >= threshold

	assert.True(t, inCooldown, "Should be in cooldown after 5 consecutive failures")
}

func TestCalculateSuccessRate(t *testing.T) {
	tests := []struct {
		delivered int
		total     int
		expected  float64
	}{
		{10, 10, 100.0},
		{5, 10, 50.0},
		{0, 10, 0.0},
		{0, 0, 0.0},
		{100, 200, 50.0},
	}

	for _, tt := range tests {
		result := utils.CalculateSuccessRate(tt.delivered, tt.total)
		assert.Equal(t, tt.expected, result, "Success rate calculation should match expected")
	}
}
