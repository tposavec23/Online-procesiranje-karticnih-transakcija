package httpclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sevenpay/backend/services/bank-communication/internal/bank"
)

var sale = bank.Request{PAN: "5555555555554444", Expiry: "2812", Amount: 1299}

// newBank starts a fake bank that gives the same answer to every sale and returns its URL.
func newBank(t *testing.T, status int, body string) string {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	return srv.URL
}

func TestAuthorize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		want bank.Response
	}{
		{name: "approved", body: `{"result":"approved","authCode":"ABC123"}`,
			want: bank.Response{IsApproved: true, ResponseCode: "approved", AuthCode: "ABC123"}},
		{name: "declined", body: `{"result":"declined","reason":"do_not_honor"}`,
			want: bank.Response{ResponseCode: "do_not_honor"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client, err := New(newBank(t, http.StatusOK, tc.body))
			require.NoError(t, err)

			got, err := client.Authorize(t.Context(), sale)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestAuthorize_invalidRequest(t *testing.T) {
	t.Parallel()

	client, err := New(newBank(t, http.StatusBadRequest, `{"error":"invalid sale request"}`))
	require.NoError(t, err)

	_, err = client.Authorize(t.Context(), sale)

	assert.ErrorIs(t, err, bank.ErrInvalidRequest)
}

func TestAuthorize_unavailable(t *testing.T) {
	t.Parallel()

	client, err := New("http://127.0.0.1:1") // nothing listens here
	require.NoError(t, err)

	_, err = client.Authorize(t.Context(), sale)

	assert.ErrorIs(t, err, bank.ErrUnavailable)
}

func TestAuthorize_noAnswerInTime(t *testing.T) {
	t.Parallel()

	answer := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		<-answer // the bank answers only when the test ends
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(answer) })
	client, err := New(srv.URL)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	_, err = client.Authorize(ctx, sale)

	assert.ErrorIs(t, err, bank.ErrUnavailable)
}
