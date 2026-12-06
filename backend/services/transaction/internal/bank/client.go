// Package bank asks the bank-communication service over HTTP to authorize payments.
package bank

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"sevenpay/backend/services/transaction/internal/transaction"
)

const maxResponseBytes = 64 * 1024

// Client sends authorizations to a bank-communication service. It is safe for concurrent use.
type Client struct {
	url  string
	http *http.Client
}

var _ transaction.Authorizer = (*Client)(nil)

// New returns a client for the bank-communication service at baseURL, or an error if baseURL is not an http or https
// URL with a host.
func New(baseURL string) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("bank: invalid bank-communication URL %q: want http(s)://host[:port]", baseURL)
	}

	return &Client{url: u.JoinPath("api", "authorizations").String(), http: &http.Client{}}, nil
}

// Authorize implements transaction.Authorizer. The client has no timeout of its own, so ctx must have a deadline.
func (c *Client) Authorize(ctx context.Context, a transaction.Authorization) error {
	type item struct {
		Code      string `json:"code"`
		UnitPrice int64  `json:"unitPrice"`
		Quantity  int64  `json:"quantity"`
	}
	type request struct {
		PAN    string `json:"pan"`
		Expiry string `json:"expiry"`
		Amount int64  `json:"amount"`
		Items  []item `json:"items"`
	}

	body := request{
		PAN:    a.Card.PAN(),
		Expiry: a.Card.Expiry(),
		Amount: int64(a.Amount),
		Items:  make([]item, 0, len(a.Items)),
	}
	for _, it := range a.Items {
		body.Items = append(body.Items, item{Code: it.Code, UnitPrice: int64(it.UnitPrice), Quantity: it.Quantity})
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("encode authorization: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create authorization request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("send authorization: %w", err)
	}
	defer resp.Body.Close()

	return readResponse(resp)
}

func readResponse(resp *http.Response) error {
	var body struct {
		Result string `json:"result"`
		Error  string `json:"error"`
	}
	decodeErr := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&body)

	switch {
	case resp.StatusCode == http.StatusBadRequest:
		return fmt.Errorf("%w: %s", transaction.ErrBankInvalidRequest, body.Error)
	case resp.StatusCode != http.StatusOK:
		return fmt.Errorf("bank-communication answered %s: %s", resp.Status, body.Error)
	case decodeErr != nil:
		return fmt.Errorf("read authorization response: %w", decodeErr)
	case body.Result == "declined":
		return transaction.ErrBankDeclined
	case body.Result != "approved":
		return fmt.Errorf("unexpected authorization result %q", body.Result)
	}

	return nil
}
