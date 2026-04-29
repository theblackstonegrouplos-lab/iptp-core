package shared

import (
	"testing"
)

func TestHMAC(t *testing.T) {
	payload := "test_payload"
	secret := []byte("secret_key")

	mac := HMAC(payload, secret)
	if len(mac) == 0 {
		t.Errorf("expected valid HMAC, got empty string")
	}

	if !VerifyHMAC(payload, mac, secret) {
		t.Errorf("HMAC verification failed for valid MAC")
	}

	if VerifyHMAC(payload, "invalid_mac", secret) {
		t.Errorf("HMAC verification succeeded for invalid MAC")
	}
}
