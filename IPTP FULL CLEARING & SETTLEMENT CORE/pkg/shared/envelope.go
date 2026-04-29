package shared

// Party represents a financial institution or entity.
type Party struct {
	BIC string `json:"bic" validate:"required,min=8,max=11"`
	LEI string `json:"lei" validate:"required,len=20"`
}

// Header contains message metadata and routing info.
type Header struct {
	ProtocolVersion string `json:"protocol_version" validate:"required"`
	MessageType     string `json:"message_type" validate:"required"`
	MessageID       string `json:"message_id" validate:"required,uuid"`
	SessionID       string `json:"session_id" validate:"required,uuid"`
	Timestamp       string `json:"timestamp" validate:"required,datetime=2006-01-02T15:04:05Z07:00"`
	Sender          Party  `json:"sender" validate:"required"`
	Receiver        Party  `json:"receiver" validate:"required"`
	Priority        string `json:"priority" validate:"required,oneof=HIGH NORMAL LOW"`
	DeliveryMode    string `json:"delivery_mode" validate:"required,oneof=REALTIME BATCH"`
	TTL             int    `json:"ttl" validate:"required,gt=0"`
	TraceID         string `json:"trace_id" validate:"required,uuid"`
}

// Security contains hash and possibly other cryptographic signatures.
type Security struct {
	Hash string `json:"hash" validate:"required"`
}

// Routing defines the message path and fallback behavior.
type Routing struct {
	NextHop   string   `json:"next_hop" validate:"required"`
	RoutePath []string `json:"route_path" validate:"required,min=1"`
	Failover  bool     `json:"failover"`
}

// Audit tracks changes or states for compliance.
type Audit struct {
	Hash string `json:"hash"`
}

// IPTPEnvelope wraps all message components securely.
// Struct tags added for payload validation.
type IPTPEnvelope struct {
	Header   Header   `json:"header" validate:"required"`
	Security Security `json:"security" validate:"required"`
	Routing  Routing  `json:"routing" validate:"required"`
	Payload  string   `json:"payload" validate:"required"`
	Audit    Audit    `json:"audit,omitempty"`
}
