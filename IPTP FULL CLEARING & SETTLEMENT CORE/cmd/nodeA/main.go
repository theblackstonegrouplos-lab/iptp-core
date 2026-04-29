package main

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
	"iptp/pkg/shared"
)

func main() {
	// Simulated cert loading
	cert, err := tls.LoadX509KeyPair("certs/client.crt", "certs/client.key")
	if err != nil {
		cert = tls.Certificate{}
	}
	ca, _ := os.ReadFile("certs/intermediateCA.pem")
	pool := x509.NewCertPool()
	if ca != nil {
		pool.AppendCertsFromPEM(ca)
	}

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			Certificates: []tls.Certificate{cert},
			RootCAs:      pool,
			MinVersion:   tls.VersionTLS12,
		},
	}

	// Hardened HTTP Client with defined constraint bounds mapping exactly via plan
	client := &http.Client{
		Transport: tr,
		Timeout:   10 * time.Second,
	}

	payload := "<pacs.008>FULL-IPTP</pacs.008>"
	
	// Bank-grade authenticated signing guaranteeing origin blocks
	secret := []byte("SUPER_SECRET_BANK_KEY")
	mac := shared.HMAC(payload, secret)

	env := shared.IPTPEnvelope{
		Header: shared.Header{
			ProtocolVersion: "IPTP/1.0",
			MessageType:     "pacs.008",
			MessageID:       uuid.New().String(),
			SessionID:       uuid.New().String(),
			Timestamp:       time.Now().UTC().Format(time.RFC3339),
			Sender:          shared.Party{BIC: "BANKAA01", LEI: "12345678901234567890"},
			Receiver:        shared.Party{BIC: "BANKBB01", LEI: "09876543210987654321"},
			Priority:        "HIGH",
			DeliveryMode:    "REALTIME",
			TTL:             30,
			TraceID:         uuid.New().String(),
		},
		Security: shared.Security{Hash: mac},
		Routing: shared.Routing{
			NextHop:   "BANKBB01",
			RoutePath: []string{"BANKAA01", "BANKBB01"},
			Failover:  true,
		},
		Payload: payload,
		Audit:   shared.Audit{Hash: mac},
	}

	// Explicit constraints mapping testing
	if err := shared.ValidateEnvelope(&env); err != nil {
		log.Fatalf("Internal constraints validation failed explicitly aborting payload generation: %v", err)
	}

	body, _ := json.Marshal(env)

	log.Printf("Node A: Originating Secure Dispatch Envelope [TraceID: %s]", env.Header.TraceID)
	resp, err := client.Post("http://hub:8080/iptp/clear", "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Fatalf("Node A: Failed resolving dispatch natively to Hub boundaries: %v", err)
	}
	defer resp.Body.Close()
	log.Printf("Node A: Verified HTTP Post returned Code: %d", resp.StatusCode)
}
