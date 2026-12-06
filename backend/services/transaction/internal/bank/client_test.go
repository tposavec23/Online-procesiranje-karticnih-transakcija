package bank_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sevenpay/backend/services/transaction/internal/bank"
	"sevenpay/backend/services/transaction/internal/transaction"
)

func exampleAuthorization(t *testing.T) transaction.Authorization {
	t.Helper()

	card, err := transaction.NewCard("3650788453316173", "2705")
	require.NoError(t, err)

	return transaction.Authorization{
		Card:   card,
		Amount: 1299,
		Items: []transaction.Item{
			{Code: "123456-7890", UnitPrice: 400, Quantity: 3},
			{Code: "AFF-32-423", UnitPrice: 99, Quantity: 1},
		},
	}
}

// startBankCommunication starts a server that answers every request with status and body, and returns the client for
// it and the last request body it received.
func startBankCommunication(t *testing.T, status int, body string) (*bank.Client, *string) {
	t.Helper()

	var received string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST /api/authorizations", r.Method+" "+r.URL.Path)
		b, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		received = string(b)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)

	client, err := bank.New(srv.URL)
	require.NoError(t, err)

	return client, &received
}

func TestAuthorize_approved(t *testing.T) {
	t.Parallel()

	client, received := startBankCommunication(t, http.StatusOK,
		`{"result":"approved","responseCode":"00","authCode":"AB12CD"}`)

	err := client.Authorize(t.Context(), exampleAuthorization(t))

	require.NoError(t, err)
	assert.JSONEq(t, `{"pan":"3650788453316173","expiry":"2705","amount":1299,"items":[
		{"code":"123456-7890","unitPrice":400,"quantity":3},{"code":"AFF-32-423","unitPrice":99,"quantity":1}]}`, *received)
}

func TestAuthorize_declined(t *testing.T) {
	t.Parallel()

	client, _ := startBankCommunication(t, http.StatusOK, `{"result":"declined","responseCode":"51"}`)

	err := client.Authorize(t.Context(), exampleAuthorization(t))

	require.ErrorIs(t, err, transaction.ErrBankDeclined)
}

func TestAuthorize_errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name               string
		status             int
		body               string
		wantInvalidRequest bool
	}{
		{
			name:               "rejected by the bank's format",
			status:             http.StatusBadRequest,
			body:               `{"error":"bank: invalid request"}`,
			wantInvalidRequest: true,
		},
		{name: "rejected without a json body", status: http.StatusBadRequest, body: "Bad Request", wantInvalidRequest: true},
		{name: "bank failed", status: http.StatusBadGateway, body: `{"error":"bank request failed"}`},
		{name: "unknown result", status: http.StatusOK, body: `{"result":"maybe"}`},
		{name: "not json", status: http.StatusOK, body: `ok`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client, _ := startBankCommunication(t, tc.status, tc.body)

			err := client.Authorize(t.Context(), exampleAuthorization(t))

			require.Error(t, err)
			assert.Equal(t, tc.wantInvalidRequest, errors.Is(err, transaction.ErrBankInvalidRequest))
			// A failure must never look like a decline: the charge would be final, though the bank may have charged.
			assert.NotErrorIs(t, err, transaction.ErrBankDeclined)
		})
	}
}

func TestAuthorize_deadline(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The server only notices that the client has gone once the request body is read.
		_, _ = io.Copy(io.Discard, r.Body)
		<-r.Context().Done() // never answers
	}))
	t.Cleanup(srv.Close)
	client, err := bank.New(srv.URL)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	err = client.Authorize(ctx, exampleAuthorization(t))

	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.Less(t, time.Since(start), time.Second, "the call must end at the deadline of the context")
}

func TestNew_invalidURL(t *testing.T) {
	t.Parallel()

	for _, url := range []string{"", "localhost:8084", "ftp://localhost:8084", "http://"} {
		_, err := bank.New(url)
		assert.Error(t, err, url)
	}
}
