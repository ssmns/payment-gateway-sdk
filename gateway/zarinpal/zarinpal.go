package zarinpal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/ssmns/payment-gateway-sdk/gateway"
)

// Config holds the ZarinPal gateway configuration.
type Config struct {
	Sandbox     bool   // Use sandbox environment.
	MerchantID  string // Merchant UUID.
	AccessToken string // Access token for GraphQL APIs.
}

// Gateway implements gateway.Gateway for ZarinPal.
type Gateway struct {
	config     Config
	baseURL    string
	graphqlURL string
	httpClient *http.Client
}

// Compile-time interface checks.
var (
	_ gateway.Gateway           = (*Gateway)(nil)
	_ gateway.Refunder          = (*Gateway)(nil)
	_ gateway.TransactionLister = (*Gateway)(nil)
	_ gateway.FeeCalculator     = (*Gateway)(nil)
	_ gateway.Reverser          = (*Gateway)(nil)
	_ gateway.UnverifiedLister  = (*Gateway)(nil)
)

const (
	sandboxURL    = "https://sandbox.zarinpal.com"
	productionURL = "https://payment.zarinpal.com"
	graphqlURL    = "https://next.zarinpal.com/api/v4/graphql/"
	userAgent     = "PaymentGatewaySdk/1.0 (ZarinPal)"
)

// New creates a new ZarinPal gateway.
func New(cfg Config) *Gateway {
	baseURL := productionURL
	if cfg.Sandbox {
		baseURL = sandboxURL
	}
	return &Gateway{
		config:     cfg,
		baseURL:    baseURL,
		graphqlURL: graphqlURL,
		httpClient: &http.Client{},
	}
}

// Name returns "zarinpal".
func (g *Gateway) Name() string { return "zarinpal" }

// --- internal HTTP helpers ---

func (g *Gateway) doREST(method, endpoint string, data map[string]any) (map[string]any, error) {
	payload := map[string]any{"merchant_id": g.config.MerchantID}
	for k, v := range data {
		payload[k] = v
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: marshal: %v", gateway.ErrRequestFailed, err)
	}

	req, err := http.NewRequest(method, g.baseURL+endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", gateway.ErrRequestFailed, err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	return g.execute(req)
}

func (g *Gateway) doGraphQL(query string, variables map[string]any) (map[string]any, error) {
	body, err := json.Marshal(map[string]any{"query": query, "variables": variables})
	if err != nil {
		return nil, fmt.Errorf("%w: marshal: %v", gateway.ErrRequestFailed, err)
	}

	req, err := http.NewRequest("POST", g.graphqlURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", gateway.ErrRequestFailed, err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if g.config.AccessToken != "" {
		req.Header.Set("Authorization", "Bearer "+g.config.AccessToken)
	}

	return g.execute(req)
}

func (g *Gateway) execute(req *http.Request) (map[string]any, error) {
	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", gateway.ErrRequestFailed, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%w: read body: %v", gateway.ErrRequestFailed, err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &gateway.ErrResponse{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	var result map[string]any
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("%w: unmarshal: %v", gateway.ErrRequestFailed, err)
	}
	return result, nil
}
