package asaas

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	defaultTimeout  = 20 * time.Second
	maxResponseSize = 2 * 1024 * 1024
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewClient(baseURL string, apiKey string) (*Client, error) {
	if strings.TrimSpace(baseURL) == "" {
		return nil, fmt.Errorf("asaas base URL is required")
	}

	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("asaas API Key is required")
	}

	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}, nil
}
