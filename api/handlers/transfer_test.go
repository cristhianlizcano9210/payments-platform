package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cristhian/payments-platform/blockchain"
	"github.com/cristhian/payments-platform/handlers"
	_ "github.com/cristhian/payments-platform/vendors"
)

// mockBlockchainServer creates a test HTTP server simulating the blockchain service.
func mockBlockchainServer(status string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": status})
	}))
}

func TestTransfer_ValidTxHash_VendorA(t *testing.T) {
	srv := mockBlockchainServer("confirmed")
	defer srv.Close()

	t.Setenv("BLOCKCHAIN_URL", srv.URL)
	bc := blockchain.NewClient()

	body, _ := json.Marshal(map[string]interface{}{
		"amount": 100, "vendor": "vendorA", "txhash": "0xabc",
	})
	req := httptest.NewRequest(http.MethodPost, "/transfer", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handlers.TransferHandler(bc)(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["status"] != "success" {
		t.Fatalf("expected 'success', got %v", resp["status"])
	}
}

func TestTransfer_InvalidTxHash(t *testing.T) {
	srv := mockBlockchainServer("not found")
	defer srv.Close()

	t.Setenv("BLOCKCHAIN_URL", srv.URL)
	bc := blockchain.NewClient()

	body, _ := json.Marshal(map[string]interface{}{
		"amount": 100, "vendor": "vendorA", "txhash": "0xinvalid",
	})
	req := httptest.NewRequest(http.MethodPost, "/transfer", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handlers.TransferHandler(bc)(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", w.Code)
	}
	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["error"] != "not found" {
		t.Fatalf("expected 'not found', got %v", resp["error"])
	}
}

func TestTransfer_UnknownVendor(t *testing.T) {
	srv := mockBlockchainServer("confirmed")
	defer srv.Close()

	t.Setenv("BLOCKCHAIN_URL", srv.URL)
	bc := blockchain.NewClient()

	body, _ := json.Marshal(map[string]interface{}{
		"amount": 100, "vendor": "vendorZ", "txhash": "0xabc",
	})
	req := httptest.NewRequest(http.MethodPost, "/transfer", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handlers.TransferHandler(bc)(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestTransfer_VendorB(t *testing.T) {
	srv := mockBlockchainServer("confirmed")
	defer srv.Close()

	t.Setenv("BLOCKCHAIN_URL", srv.URL)
	bc := blockchain.NewClient()

	body, _ := json.Marshal(map[string]interface{}{
		"amount": 50, "vendor": "vendorB", "txhash": "0xdef",
	})
	req := httptest.NewRequest(http.MethodPost, "/transfer", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handlers.TransferHandler(bc)(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["status"] != "pending" {
		t.Fatalf("expected 'pending', got %v", resp["status"])
	}
}
