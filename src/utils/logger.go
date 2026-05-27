package utils

import (
	"log"
	"time"
)

func LogRequest(method, path string, status int, latency time.Duration) {
	log.Printf("[%s] %s - %d - %v", method, path, status, latency)
}

func LogInfo(message string) {
	log.Printf("[INFO] %s", message)
}

func LogError(message string, err error) {
	log.Printf("[ERROR] %s: %v", message, err)
}

func LogWarning(message string) {
	log.Printf("[WARNING] %s", message)
}
