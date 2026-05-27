package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
)

func GenerateUUID() string {
	return uuid.New().String()
}

func GenerateAppID() string {
	return "app_" + uuid.New().String()[:8]
}

func GenerateSubscriptionID() string {
	return "sub_" + uuid.New().String()[:8]
}

func GenerateEventID() string {
	return "evt_" + uuid.New().String()[:8]
}

func GenerateJobID() string {
	return "job_" + uuid.New().String()[:8]
}

func GenerateReportID() string {
	return "rpt_" + uuid.New().String()[:8]
}

func ComputeHMAC256(payload, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(payload))
	return hex.EncodeToString(h.Sum(nil))
}

func VerifySignature(payload, signature, secret string) bool {
	computed := ComputeHMAC256(payload, secret)
	return hmac.Equal([]byte(computed), []byte(signature))
}

func CalculateBackoff(retryCount int, baseInterval int, multiplier float64, maxInterval int) time.Duration {
	interval := float64(baseInterval) * powFloat(multiplier, retryCount)
	if int(interval) > maxInterval {
		interval = float64(maxInterval)
	}
	return time.Duration(int(interval)) * time.Second
}

func powFloat(base float64, exp int) float64 {
	result := 1.0
	for i := 0; i < exp; i++ {
		result *= base
	}
	return result
}

func GetCurrentDate() string {
	return time.Now().Format("2006-01-02")
}

func CalculatePriority(eventType string, failureDuration time.Duration, customerLevel int) int {
	basePriority := 0

	switch eventType {
	case "payment.success":
		basePriority += 30
	case "payment.failed":
		basePriority += 25
	case "order.created":
		basePriority += 20
	case "order.updated":
		basePriority += 15
	default:
		basePriority += 10
	}

	if failureDuration.Hours() > 24 {
		basePriority += 20
	} else if failureDuration.Hours() > 6 {
		basePriority += 10
	}

	basePriority += customerLevel * 5

	return basePriority
}

func CalculateSuccessRate(delivered, total int) float64 {
	if total == 0 {
		return 0.0
	}
	return float64(delivered) / float64(total) * 100
}
