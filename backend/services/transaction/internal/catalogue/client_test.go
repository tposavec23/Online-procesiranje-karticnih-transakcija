package catalogue

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"sevenpay/backend/services/transaction/internal/transaction"
)

func TestDecreaseStock(t *testing.T) {
	transactionID := "550e8400-e29b-41d4-a716-446655440000"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}

		if r.URL.Path != "/internal/articles/stock/decrease" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		if r.Header.Get("X-Internal-Secret") != "test-secret" {
			t.Error("incorrect internal secret")
		}

		if r.Header.Get("Content-Type") != "application/json" {
			t.Error("incorrect content type")
		}

		var body struct {
			TransactionID string `json:"transactionId"`
			Items         []struct {
				Code     string `json:"code"`
				Quantity int64  `json:"quantity"`
			} `json:"items"`
		}

		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		if body.TransactionID != transactionID {
			t.Error("incorrect transaction ID")
		}

		if len(body.Items) != 1 {
			t.Error("incorrect number of items")
		} else if body.Items[0].Code != "A001" || body.Items[0].Quantity != 2 {
			t.Error("incorrect item data")
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client, err := New(server.URL, "test-secret")
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = client.DecreaseStock(ctx, transactionID, []transaction.Item{
		{Code: "A001", Quantity: 2},
	})

	if err != nil {
		t.Fatal(err)
	}
}

func TestDecreaseStockFailure(t *testing.T) {
	for _, status := range []int{
		http.StatusBadRequest,
		http.StatusUnauthorized,
		http.StatusConflict,
		http.StatusInternalServerError,
		http.StatusServiceUnavailable,
	} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
			}))
			defer server.Close()

			client, err := New(server.URL, "test-secret")
			if err != nil {
				t.Fatal(err)
			}

			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			err = client.DecreaseStock(ctx, "550e8400-e29b-41d4-a716-446655440000", []transaction.Item{
				{Code: "A001", Quantity: 2},
			})

			if err == nil {
				t.Error("expected stock update error")
			}
		})
	}
}

func TestNewInvalidConfiguration(t *testing.T) {
	if _, err := New("invalid-url", "test-secret"); err == nil {
		t.Error("expected invalid URL error")
	}

	if _, err := New("http://catalogue:8081", ""); err == nil {
		t.Error("expected missing secret error")
	}
}
