package swiftal2

import (
	"fmt"
	"os"
	"path/filepath"
)

// AutoClient structurally holds folder boundaries establishing FileAct directory states.
type AutoClient struct {
	EmissionDir  string
	ReceptionDir string
	SecretHex    string
}

// NewAutoClient mounts routing pathways guaranteeing File boundaries successfully.
func NewAutoClient(emission, reception, secret string) *AutoClient {
	os.MkdirAll(emission, 0755)
	os.MkdirAll(reception, 0755)
	
	return &AutoClient{
		EmissionDir:  emission,
		ReceptionDir: reception,
		SecretHex:    secret,
	}
}

// EmitFile executes a discrete structural LAU hash natively dumping it toward the Emission context safely.
func (ac *AutoClient) EmitFile(filename string, payload string) error {
	lau := GenerateLAU(payload, ac.SecretHex)
	
	// Conforms standard Alliance struct syntax guaranteeing payload compatibility
	signedPayload := fmt.Sprintf("{S:{MAC:%s}}\n%s", lau, payload)

	targetPath := filepath.Join(ac.EmissionDir, filename)
	
	err := os.WriteFile(targetPath, []byte(signedPayload), 0644)
	if err != nil {
		return fmt.Errorf("failed dropping SWIFT emission natively: %w", err)
	}
	return nil
}
