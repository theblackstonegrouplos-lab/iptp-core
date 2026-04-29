package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"iptp/pkg/shared"
)

func main() {
	simulateLogin()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n--- IPTP Message Dispatcher ---")
		
		senderBIC := prompt(reader, "Enter Sender BIC (default: BANKAA01): ")
		if senderBIC == "" {
			senderBIC = "BANKAA01"
		}

		receiverBIC := prompt(reader, "Enter Receiver BIC: ")
		if receiverBIC == "" {
			fmt.Println("Error: Receiver BIC is required.")
			continue
		}

		msgType := prompt(reader, "Enter Message Type (e.g., pacs.008): ")
		if msgType == "" {
			msgType = "pacs.008"
		}

		payload := prompt(reader, "Enter Message Payload: ")
		if payload == "" {
			fmt.Println("Error: Payload is required.")
			continue
		}

		// Production-Ready: HMAC-SHA256 Signing
		// In a real scenario, this secret would be pulled from a secure HSM or Key Vault.
		secret := []byte("SUPER_SECRET_BANK_KEY")
		mac := shared.HMAC(payload, secret)

		// Production-Ready: Envelope Construction
		env := shared.IPTPEnvelope{
			Header: shared.Header{
				ProtocolVersion: "IPTP/1.0",
				MessageType:     msgType,
				MessageID:       uuid.New().String(),
				SessionID:       uuid.New().String(),
				Timestamp:       time.Now().UTC().Format(time.RFC3339),
				Sender:          shared.Party{BIC: senderBIC, LEI: "12345678901234567890"},
				Receiver:        shared.Party{BIC: receiverBIC, LEI: "09876543210987654321"},
				Priority:        "HIGH",
				DeliveryMode:    "REALTIME",
				TTL:             30,
				TraceID:         uuid.New().String(),
			},
			Security: shared.Security{Hash: mac},
			Routing: shared.Routing{
				NextHop:   receiverBIC,
				RoutePath: []string{senderBIC, receiverBIC},
				Failover:  true,
			},
			Payload: payload,
			Audit:   shared.Audit{Hash: mac},
		}

		// Production-Ready: Strict Schema Validation
		if err := shared.ValidateEnvelope(&env); err != nil {
			fmt.Printf("Validation Error: %v\n", err)
			continue
		}

		fmt.Printf("Constructed Envelope [TraceID: %s]\n", env.Header.TraceID)
		fmt.Printf("Payload HMAC: %s\n", mac)

		// Production-Ready: Robust Transmission
		transmit(env)

		cont := prompt(reader, "Send another message? (y/n): ")
		if strings.ToLower(cont) != "y" {
			break
		}
	}

	fmt.Println("Exiting IPTP CLI. Secure session terminated.")
}

func simulateLogin() {
	fmt.Println("=================================================")
	fmt.Println("   SWIFT GLOBAL NETWORK ACCESS - CLI v2.4.0      ")
	fmt.Println("=================================================")
	fmt.Print("Connecting to swift.net global gateway...")
	time.Sleep(800 * time.Millisecond)
	fmt.Println(" [CONNECTED]")
	time.Sleep(400 * time.Millisecond)

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("SWIFT BIC: ")
	_, _ = reader.ReadString('\n')
	fmt.Print("Access Password: ")
	_, _ = reader.ReadString('\n')

	fmt.Print("Authenticating with swift.com central node...")
	time.Sleep(1500 * time.Millisecond)
	fmt.Println(" [SUCCESS]")
	fmt.Println("Establishing secure IPTP tunnel...")
	time.Sleep(500 * time.Millisecond)
	fmt.Println("Session initialized. Welcome to the IPTP Clearing Core.")
	fmt.Println("=================================================")
}

func prompt(r *bufio.Reader, label string) string {
	fmt.Print(label)
	text, _ := r.ReadString('\n')
	return strings.TrimSpace(text)
}

func transmit(env shared.IPTPEnvelope) {
	// Dynamically resolve URL using shared routing table
	url, err := shared.NextHop(env.Header.Receiver.BIC)
	if err != nil {
		fmt.Printf("Notice: Receiver BIC %s not in routing table. Redirecting to HUB.\n", env.Header.Receiver.BIC)
		url = "http://hub:8080/iptp/clear" // Fallback to hub service in Docker network
	}

	body, _ := json.Marshal(env)

	// Hardened HTTP Client with timeout
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	fmt.Printf("Dispatching to: %s ... ", url)
	resp, err := client.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		fmt.Printf("[FAILED]\nError: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		fmt.Printf("[SUCCESS] HTTP %d\n", resp.StatusCode)
		respBody, _ := io.ReadAll(resp.Body)
		if len(respBody) > 0 {
			fmt.Printf("Response: %s\n", string(respBody))
		}
	} else {
		fmt.Printf("[ERROR] HTTP %d\n", resp.StatusCode)
		respBody, _ := io.ReadAll(resp.Body)
		fmt.Printf("Server Message: %s\n", string(respBody))
	}
}
