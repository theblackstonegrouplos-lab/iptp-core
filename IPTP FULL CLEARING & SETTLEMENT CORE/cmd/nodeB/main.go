package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"iptp/pkg/shared"
)

var secret = []byte("SUPER_SECRET_BANK_KEY")

func handler(w http.ResponseWriter, r *http.Request) {
	var env shared.IPTPEnvelope
	if err := json.NewDecoder(r.Body).Decode(&env); err != nil {
		http.Error(w, `{"error":"invalid_json_formatting"}`, http.StatusBadRequest)
		return
	}

	if err := shared.ValidateEnvelope(&env); err != nil {
		http.Error(w, `{"error":"schema_structural_corruption"}`, http.StatusBadRequest)
		return
	}

	if !shared.VerifyHMAC(env.Payload, env.Security.Hash, secret) {
		http.Error(w, `{"error":"integrity_verification_failed"}`, http.StatusUnauthorized)
		return
	}

	log.Printf("Node B: NATIVE SETTLEMENT VERIFIED OK. Trace Identifier: [%s] Origin: [%s]", env.Header.TraceID, env.Header.MessageID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"FINALIZED_AND_SECURED"}`))
}

func main() {
	http.HandleFunc("/iptp/receive", handler)

	srv := &http.Server{
		Addr:         ":8080",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	log.Println("Node B: Executing receiver structurally on bounds :8080...")
	log.Fatal(srv.ListenAndServe())
}
