package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/cristhian/payments-platform/blockchain"
	"github.com/cristhian/payments-platform/middleware"
	"github.com/cristhian/payments-platform/vendors"
)

type transferRequest struct {
	Amount float64 `json:"amount"`
	Vendor string  `json:"vendor"`
	TxHash string  `json:"txhash"`
}

type errorResponse struct {
	Error string `json:"error"`
}

// TransferHandler handles POST /transfer
func TransferHandler(bc *blockchain.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		start := time.Now()

		var req transferRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(errorResponse{Error: "invalid request body"})
			return
		}

		if req.TxHash == "" || req.Vendor == "" || req.Amount <= 0 {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(errorResponse{Error: "amount, vendor and txhash are required"})
			return
		}

		// Validate txhash with mock blockchain service
		txStatus, err := bc.Validate(req.TxHash)
		if err != nil {
			log.Printf(`{"event":"txhash_validation_error","txhash":"%s","error":"%s"}`, req.TxHash, err)
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(errorResponse{Error: "blockchain service error"})
			return
		}

		middleware.RecordTxhash(txStatus)
		log.Printf(`{"event":"txhash_validated","txhash":"%s","status":"%s"}`, req.TxHash, txStatus)

		if txStatus != "confirmed" {
			middleware.RecordRequest(req.Vendor, false, time.Since(start))
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(errorResponse{Error: "not found"})
			return
		}

		// Route to vendor
		vendor, err := vendors.Get(req.Vendor)
		if err != nil {
			middleware.RecordRequest(req.Vendor, false, time.Since(start))
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(errorResponse{Error: err.Error()})
			return
		}

		result, err := vendor.ProcessTransfer(req.Amount, req.TxHash)
		if err != nil {
			middleware.RecordRequest(req.Vendor, false, time.Since(start))
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(errorResponse{Error: "vendor processing error"})
			return
		}

		middleware.RecordRequest(req.Vendor, true, time.Since(start))
		log.Printf(`{"event":"transfer_processed","vendor":"%s","txhash":"%s","amount":%f}`, req.Vendor, req.TxHash, req.Amount)
		json.NewEncoder(w).Encode(result)
	}
}
