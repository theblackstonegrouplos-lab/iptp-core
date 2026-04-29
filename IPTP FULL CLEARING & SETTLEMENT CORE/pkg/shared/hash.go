package shared

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

// Hash securely computes a SHA-256 hash of a string payload.
func Hash(p string) string {
	return HashBytes([]byte(p))
}

// HashBytes computes a SHA-256 hash of a byte slice.
func HashBytes(p []byte) string {
	h := sha256.Sum256(p)
	return hex.EncodeToString(h[:])
}

// HMAC computes an authenticated HMAC-SHA256 of the payload using a secret key.
func HMAC(p string, secret []byte) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(p))
	return hex.EncodeToString(h.Sum(nil))
}

// VerifyHMAC securely verifies the HMAC in constant time to prevent timing attacks.
func VerifyHMAC(p, expected string, secret []byte) bool {
	mac := HMAC(p, secret)
	return hmac.Equal([]byte(mac), []byte(expected))
}
