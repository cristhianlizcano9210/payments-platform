package blockchain

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// Client talks to the mock blockchain service.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

type validationResponse struct {
	Status string `json:"status"`
}

// NewClient creates a blockchain client using BLOCKCHAIN_URL env var (default: http://blockchain:8081).
func NewClient() *Client {
	url := os.Getenv("BLOCKCHAIN_URL")
	if url == "" {
		url = "http://blockchain:8081"
	}
	return &Client{
		baseURL:    url,
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

// Validate returns "confirmed" or "not found" for a given txhash.
func (c *Client) Validate(txhash string) (string, error) {
	resp, err := c.httpClient.Get(fmt.Sprintf("%s/validate/%s", c.baseURL, txhash))
	if err != nil {
		return "", fmt.Errorf("blockchain service unreachable: %w", err)
	}
	defer resp.Body.Close()

	var result validationResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("invalid response from blockchain service: %w", err)
	}
	return result.Status, nil
}
