package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/cristhian/payments-platform/blockchain"
	"github.com/cristhian/payments-platform/handlers"
	"github.com/cristhian/payments-platform/middleware"

	// Import vendors to trigger their init() registration
	_ "github.com/cristhian/payments-platform/vendors"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	bc := blockchain.NewClient()

	r := mux.NewRouter()
	r.Use(middleware.Logger)

	r.HandleFunc("/transfer", handlers.TransferHandler(bc)).Methods(http.MethodPost)
	r.Handle("/metrics", promhttp.Handler()).Methods(http.MethodGet)
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	}).Methods(http.MethodGet)

	log.Printf(`{"event":"server_start","port":"%s"}`, port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
