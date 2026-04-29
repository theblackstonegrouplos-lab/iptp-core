package swiftal2

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// GenerateLAU computes the strict Local Authentication AL2 Signature logic preventing interception payloads natively.
func GenerateLAU(payload string, secretHex string) string {
	key, _ := hex.DecodeString(secretHex)
	// Cryptographically secure natively blocking external insertions
	h := hmac.New(sha256.New, key)
	h.Write([]byte(payload))
	return strings.ToUpper(hex.EncodeToString(h.Sum(nil)))
}

// VerifyLAU isolates signature validation explicitly for decoupled FileAct receipts cleanly verifying upstream hashes.
func VerifyLAU(payload, expectedLAU string, secretHex string) bool {
	calculated := GenerateLAU(payload, secretHex)
	return hmac.Equal([]byte(calculated), []byte(expectedLAU))
}
