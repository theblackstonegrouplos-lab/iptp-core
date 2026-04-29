package swiftal2

import (
	"encoding/xml"
	"fmt"
	"iptp/pkg/shared"
)

// SWIFTDocument structure mapping native IPTP into MX boundaries successfully mimicking SWIFT standards.
type SWIFTDocument struct {
	XMLName xml.Name `xml:"Document"`
	Message string   `xml:"pacs.008"`
	Sender  string   `xml:"SenderBIC"`
}

// MapToMX parses internal architectural boundaries extracting elements generating FileAct-compliant XML blocks safely.
func MapToMX(env *shared.IPTPEnvelope) (string, error) {
	doc := SWIFTDocument{
		Message: env.Payload,
		Sender:  env.Header.Sender.BIC,
	}

	raw, err := xml.Marshal(doc)
	if err != nil {
		return "", fmt.Errorf("failed marshalling IPTP structurally toward standard AL2 XML layouts natively: %w", err)
	}

	return string(raw), nil
}
