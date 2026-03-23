package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

// validHashes is the predefined list of "confirmed" txhashes.
var validHashes = map[string]bool{
	"0xabc123": true,
	"0xdef456": true,
	"0x111111": true,
	"0x222222": true,
	"0x333333": true,
}

func main() {
	http.HandleFunc("/validate/", func(w http.ResponseWriter, r *http.Request) {
		txhash := strings.TrimPrefix(r.URL.Path, "/validate/")
		w.Header().Set("Content-Type", "application/json")

		status := "not found"
		if validHashes[txhash] {
			status = "confirmed"
		}

		log.Printf(`{"event":"txhash_validated","txhash":"%s","status":"%s"}`, txhash, status)
		json.NewEncoder(w).Encode(map[string]string{"status": status})
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	log.Println(`{"event":"blockchain_mock_start","port":"8081"}`)
	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
