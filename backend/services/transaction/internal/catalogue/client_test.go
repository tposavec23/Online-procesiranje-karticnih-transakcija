package catalogue

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sevenpay/backend/services/transaction/internal/transaction"
)

func TestDecreaseStock(t *testing.T) {
	t.Parallel()

	transactionID := uuid.NewV7()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/internal/articles/stock/decrease", r.URL.Path)
		assert.Equal(t, "test-secret", r.Header.Get("X-Internal-Secret"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		var body struct {
			TransactionID string `json:"transactionId"`
			Items         []struct {
				Code     string `json:"code"`
				Quantity int64  `json:"quantity"`
			} `json:"items"`
		}

		if !assert.NoError(t, json.NewDecoder(r.Body).Decode(&body)) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		assert.Equal(t, transactionID.String(), body.TransactionID)

		if assert.Len(t, body.Items, 1) {
			assert.Equal(t, "A001", body.Items[0].Code)
			assert.Equal(t, int64(2), body.Items[0].Quantity)
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)

	client, err := New(server.URL, "test-secret")
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()

	err = client.DecreaseStock(ctx, transactionID, []transaction.Item{
		{Code: "A001", Quantity: 2},
	})
	require.NoError(t, err)
}

func TestDecreaseStockFailure(t *testing.T) {
	t.Parallel()

	for _, status := range []int{
		http.StatusBadRequest,
		http.StatusUnauthorized,
		http.StatusConflict,
		http.StatusInternalServerError,
		http.StatusServiceUnavailable,
	} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
			}))
			t.Cleanup(server.Close)

			client, err := New(server.URL, "test-secret")
			require.NoError(t, err)

			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()

			err = client.DecreaseStock(ctx, uuid.NewV7(), []transaction.Item{
				{Code: "A001", Quantity: 2},
			})
			require.Error(t, err)
		})
	}
}

func TestNewInvalidConfiguration(t *testing.T) {
	t.Parallel()

	_, err := New("invalid-url", "test-secret")
	require.Error(t, err)

	_, err = New("http://catalogue:8081", "")
	require.Error(t, err)
}
