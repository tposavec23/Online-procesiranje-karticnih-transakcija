// Package catalogue asks the catalogue service over HTTP to decrease stock.
package catalogue

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"uuid"

	"sevenpay/backend/services/transaction/internal/transaction"
)

// Client sends stock update requests to the catalogue service.
type Client struct {
	url    string
	secret string
	http   *http.Client
}

func New(baseURL string, secret string) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("catalogue: invalid catalogue URL")
	}

	if secret == "" {
		return nil, fmt.Errorf("catalogue: internal API secret is not set")
	}

	return &Client{
		url:    u.JoinPath("internal", "articles", "stock", "decrease").String(),
		secret: secret,
		http: &http.Client{
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

// DecreaseStock sends the sold items to the catalogue service.
// The caller must provide a context with a deadline.
func (c *Client) DecreaseStock(ctx context.Context, transactionID uuid.UUID, items []transaction.Item) error {
	type item struct {
		Code     string `json:"code"`
		Quantity int64  `json:"quantity"`
	}

	type request struct {
		TransactionID string `json:"transactionId"`
		Items         []item `json:"items"`
	}

	body := request{
		TransactionID: transactionID.String(),
		Items:         make([]item, 0, len(items)),
	}

	for _, it := range items {
		body.Items = append(body.Items, item{
			Code:     it.Code,
			Quantity: it.Quantity,
		})
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("encode stock update: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create stock update request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Secret", c.secret)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("send stock update: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("catalogue answered %s", resp.Status)
	}

	return nil
}
