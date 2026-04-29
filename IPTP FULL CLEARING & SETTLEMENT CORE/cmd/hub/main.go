package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"iptp/pkg/shared"
)

var rdb = redis.NewClient(&redis.Options{Addr: "redis:6379"})
var secret = []byte("SUPER_SECRET_BANK_KEY")

func handler(w http.ResponseWriter, r *http.Request) {
	var env shared.IPTPEnvelope
	if err := json.NewDecoder(r.Body).Decode(&env); err != nil {
		http.Error(w, `{"error":"invalid_json"}`, http.StatusBadRequest)
		return
	}

	// 1. Strict contextual verification catching nulls natively
	if err := shared.ValidateEnvelope(&env); err != nil {
		http.Error(w, `{"error":"schema_validation_failed"}`, http.StatusBadRequest)
		return
	}
	
	// 2. Strict HMAC algorithmic verification securing ingress pipelines
	if !shared.VerifyHMAC(env.Payload, env.Security.Hash, secret) {
		http.Error(w, `{"error":"integrity_verification_failed"}`, http.StatusUnauthorized)
		return
	}

	log.Printf("Hub: Validated [%s] %s -> %s", env.Header.TraceID, env.Header.Sender.BIC, env.Header.Receiver.BIC)

	// 3. Pipeline executions natively
	if err := shared.Settle(rdb, env.Header.Sender.BIC, env.Header.Receiver.BIC, 100); err != nil {
		log.Printf("Hub: Settlement execution aborted contextually [%s]: %v", env.Header.TraceID, err)
		http.Error(w, `{"error":"settlement_rejected"}`, http.StatusPaymentRequired)
		return
	}

	log.Printf("Hub: Cleared state pipeline [%s]. Proceeding downstream map.", env.Header.TraceID)

	next, err := shared.NextHop(env.Header.Receiver.BIC)
	if err != nil {
		http.Error(w, `{"error":"route_unresolved"}`, http.StatusBadGateway)
		return
	}

	body, _ := json.Marshal(env)
	
	// HTTP Client mapping directly with downstream timeout resolutions natively
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(next, "application/json", bytes.NewBuffer(body))
	if err != nil || resp.StatusCode >= 400 {
		http.Error(w, `{"error":"downstream_failure"}`, http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"SETTLED_AND_ROUTED"}`))
}

func main() {
	http.HandleFunc("/iptp/clear", handler)

	// Initialize basic blocks
	rdb.Set(shared.Ctx, "bal:HBUKGB4B", 10000000000, 0)
	rdb.Set(shared.Ctx, "bal:BNINIDJA", 5000000000, 0)
	
	// Impose strict bounds escaping exhaustive memory connections structurally mapping
	srv := &http.Server{
		Addr:         ":8080",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	log.Println("Hub: Accepting payload endpoints securely on bounds :8080...")
	log.Fatal(srv.ListenAndServe())
}
