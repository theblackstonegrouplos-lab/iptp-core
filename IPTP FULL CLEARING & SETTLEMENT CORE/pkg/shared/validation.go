package shared

import (
	"errors"
	"time"

	"github.com/go-playground/validator/v10"
)

var (
	ErrExpiredTimestamp = errors.New("timestamp is expired or too old")
	ErrInvalidTimestamp = errors.New("invalid timestamp format")
	ErrValidationFailed = errors.New("struct validation failed")
)

var structValidator = validator.New()

// ValidateTTL handles formatting explicitly avoiding arbitrary blind evaluations.
func ValidateTTL(ts string, ttl int) error {
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return ErrInvalidTimestamp
	}

	if time.Now().After(t.Add(time.Duration(ttl) * time.Second)) {
		return ErrExpiredTimestamp
	}
	return nil
}

// ValidateEnvelope uses reflection to assert all tag parameters are satisfied.
func ValidateEnvelope(env *IPTPEnvelope) error {
	err := structValidator.Struct(env)
	if err != nil {
		return err
	}
	return nil
}
