package shared

import (
	"testing"
	"time"
)

func TestValidateTTL(t *testing.T) {
	// Generate valid timestamp (now minus 5 seconds), TTL is 30
	validTs := time.Now().Add(-5 * time.Second).Format(time.RFC3339)
	err := ValidateTTL(validTs, 30)
	if err != nil {
		t.Errorf("expected nil but got %v", err)
	}

	// Generate expired timestamp (now minus 40 seconds), TTL is 30
	expiredTs := time.Now().Add(-40 * time.Second).Format(time.RFC3339)
	err = ValidateTTL(expiredTs, 30)
	if err != ErrExpiredTimestamp {
		t.Errorf("expected ErrExpiredTimestamp but got %v", err)
	}

	// Bad formatting
	err = ValidateTTL("invalid-format", 30)
	if err != ErrInvalidTimestamp {
		t.Errorf("expected ErrInvalidTimestamp but got %v", err)
	}
}

func TestValidateEnvelope(t *testing.T) {
	// Invalid because BIC is missing / length < 8
	env := IPTPEnvelope{
		Header: Header{
			Sender: Party{
				LEI: "12345678901234567890",
			},
		},
	}
	err := ValidateEnvelope(&env)
	if err == nil {
		t.Errorf("expected validation error for invalid envelope but got nil")
	}
}
