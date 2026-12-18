// Package httpclient sends authorization requests to Bank 2 over its HTTP API.
package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sevenpay/backend/libs/h2h"

	"sevenpay/backend/services/bank-communication/internal/bank"
)

const maxResponseBytes = 64 * 1024

// Client sends sales to the bank. It is safe for concurrent use.
type Client struct {
	url  string
	http *http.Client
}

// New returns a client for the bank at baseURL, or an error if baseURL is not an http or https URL with a host.
func New(baseURL string) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, errors.New("httpclient: invalid bank URL: want http(s)://host[:port]")
	}

	return &Client{url: u.JoinPath("api", "sales").String(), http: &http.Client{}}, nil
}

// Authorize sends the request as a sale and returns the bank's decision. The client has no timeout of its own, so ctx
// must have a deadline. A request the bank does not accept returns an error wrapping bank.ErrInvalidRequest; no
// connection or no response before the deadline returns an error wrapping bank.ErrUnavailable; any other error means
// the response was invalid.
func (c *Client) Authorize(ctx context.Context, req bank.Request) (bank.Response, error) {
	payload, err := json.Marshal(map[string]any{
		"pan":    req.PAN,
		"expiry": req.Expiry,
		"amount": req.Amount,
	})
	if err != nil {
		return bank.Response{}, fmt.Errorf("encode sale: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(payload))
	if err != nil {
		return bank.Response{}, fmt.Errorf("create sale request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return bank.Response{}, fmt.Errorf("%w: send sale: %w", bank.ErrUnavailable, err)
	}
	defer resp.Body.Close()

	return readResponse(resp)
}

func readResponse(resp *http.Response) (bank.Response, error) {
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusBadRequest:
		return bank.Response{}, fmt.Errorf("%w: the bank did not accept the sale", bank.ErrInvalidRequest)
	default:
		return bank.Response{}, fmt.Errorf("the bank answered %s", resp.Status)
	}

	var body struct {
		Result   string `json:"result"`
		Reason   string `json:"reason"`
		AuthCode string `json:"authCode"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&body); err != nil {
		return bank.Response{}, fmt.Errorf("read sale response: %w", err)
	}

	switch body.Result {
	case "approved":
		return bank.Response{IsApproved: true, ResponseCode: h2h.CodeApproved, AuthCode: body.AuthCode}, nil
	case "declined":
		return bank.Response{ResponseCode: body.Reason}, nil
	default:
		return bank.Response{}, fmt.Errorf("unexpected sale result %q", body.Result)
	}
}
