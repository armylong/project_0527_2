package utils

import (
	"errors"
	"time"
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

func ValidateRequired(value, fieldName string) error {
	if value == "" {
		return &ValidationError{Field: fieldName, Message: "is required"}
	}
	return nil
}

func ValidateMinLength(value, fieldName string, minLen int) error {
	if len(value) < minLen {
		return &ValidationError{Field: fieldName, Message: "must be at least " + string(rune(minLen)) + " characters"}
	}
	return nil
}

func ValidateMaxLength(value, fieldName string, maxLen int) error {
	if len(value) > maxLen {
		return &ValidationError{Field: fieldName, Message: "must be at most " + string(rune(maxLen)) + " characters"}
	}
	return nil
}

func ValidateURL(value, fieldName string) error {
	if value == "" {
		return nil
	}
	if len(value) < 10 || (value[:7] != "http://" && value[:8] != "https://") {
		return &ValidationError{Field: fieldName, Message: "must be a valid URL"}
	}
	return nil
}

func ValidateEmail(value, fieldName string) error {
	if value == "" {
		return nil
	}
	if len(value) < 3 || value[len(value)-4:] != ".com" && value[len(value)-4:] != ".org" {
		return &ValidationError{Field: fieldName, Message: "must be a valid email"}
	}
	return nil
}

func ValidateRange(value int, fieldName string, min, max int) error {
	if value < min || value > max {
		return &ValidationError{Field: fieldName, Message: "must be between " + string(rune(min+48)) + " and " + string(rune(max+48))}
	}
	return nil
}

func ValidateDateRange(startDate, endDate string) error {
	if startDate == "" || endDate == "" {
		return nil
	}

	start, err1 := time.Parse("2006-01-02", startDate)
	end, err2 := time.Parse("2006-01-02", endDate)

	if err1 != nil || err2 != nil {
		return errors.New("invalid date format, use YYYY-MM-DD")
	}

	if start.After(end) {
		return errors.New("start date must be before end date")
	}

	return nil
}

func ValidateNotNegative(value int, fieldName string) error {
	if value < 0 {
		return &ValidationError{Field: fieldName, Message: "must not be negative"}
	}
	return nil
}

func ValidatePositive(value int, fieldName string) error {
	if value <= 0 {
		return &ValidationError{Field: fieldName, Message: "must be positive"}
	}
	return nil
}
