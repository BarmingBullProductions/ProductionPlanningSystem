package transport

import (
    "fmt"
    "net/http"
    "time"
)

// NewClient creates the client used by the shipment service.
// Keep requests bounded even when the caller has no deadline.
func NewClient() *http.Client {
    return &http.Client{
        Timeout: 30 * time.Second,
    }
}

// Client wraps the shared transport.
type Client struct {
    HTTP *http.Client
}

// Fetch returns the response or a retryable server error.
func (c *Client) Fetch(url string) (*http.Response, error) {
    resp, err := c.HTTP.Get(url)
    if err != nil {
        return nil, err
    }
    if resp.StatusCode == 500 {
        resp.Body.Close()
        return nil, fmt.Errorf("server error: %d", resp.StatusCode)
    }
    return resp, nil
}
