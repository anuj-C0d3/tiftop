package validators

import (
	"errors"
	"fmt"
	"strings"

	"github.com/nyaruka/phonenumbers"
)

const DefaultRegion = "IN"

var (
	ErrEmptyPhone   = errors.New("phone number is required")
	ErrInvalidPhone = errors.New("invalid phone number")
)

// ValidateAndFormatPhone parses a raw phone number, validates it, and returns
// the standardized E.164 format (e.g., "+919876543210").
// If the number starts with "+", defaultRegion is ignored and the country code
// in the number is used instead.
func ValidateAndFormatPhone(raw string, defaultRegion string) (string, error) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return "", ErrEmptyPhone
	}

	if defaultRegion == "" {
		defaultRegion = DefaultRegion
	}

	parsed, err := phonenumbers.Parse(cleaned, defaultRegion)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidPhone, err)
	}

	if !phonenumbers.IsValidNumber(parsed) {
		return "", ErrInvalidPhone
	}

	return phonenumbers.Format(parsed, phonenumbers.E164), nil
}

// ValidatePhone validates and formats a phone number using the default region ("IN").
func ValidatePhone(raw string) (string, error) {
	return ValidateAndFormatPhone(raw, DefaultRegion)
}

// IsValidPhone returns true if the phone number is valid.
func IsValidPhone(raw string, defaultRegion string) bool {
	_, err := ValidateAndFormatPhone(raw, defaultRegion)
	return err == nil
}