package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sevenpay/backend/services/bank-communication/internal/bank"
	"sevenpay/backend/services/bank-communication/internal/server"
)

const validBody = `{"pan":"3650788453316173","expiry":"2705","amount":1299,
	"items":[{"code":"123456-7890","unitPrice":400,"quantity":3},{"code":"AFF-32-423","unitPrice":99,"quantity":1}]}`

// authorizerFunc lets a test stand in for the bank.
type authorizerFunc func(ctx context.Context, req bank.Request) (bank.Response, error)

func (f authorizerFunc) Authorize(ctx context.Context, req bank.Request) (bank.Response, error) {
	return f(ctx, req)
}

// post sends body to the API and returns the response and what the server logged.
func post(t *testing.T, authorizer server.Authorizer, body string) (*httptest.ResponseRecorder, string) {
	t.Helper()

	var logs bytes.Buffer
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/authorizations", strings.NewReader(body))
	server.New(slog.New(slog.NewJSONHandler(&logs, nil)), authorizer).ServeHTTP(rec, r)

	return rec, logs.String()
}

func TestAuthorize_approved(t *testing.T) {
	t.Parallel()

	var gotReq bank.Request
	var gotDeadline time.Time
	authorizer := authorizerFunc(func(ctx context.Context, req bank.Request) (bank.Response, error) {
		gotReq = req
		gotDeadline, _ = ctx.Deadline()
		return bank.Response{IsApproved: true, ResponseCode: "00", AuthCode: "AB12CD"}, nil
	})

	rec, _ := post(t, authorizer, validBody)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"result":"approved","responseCode":"00","authCode":"AB12CD"}`, rec.Body.String())
	want := bank.Request{PAN: "3650788453316173", Expiry: "2705", Amount: 1299, Items: []bank.Item{
		{Code: "123456-7890", UnitPrice: 400, Quantity: 3},
		{Code: "AFF-32-423", UnitPrice: 99, Quantity: 1},
	}}
	assert.Equal(t, want, gotReq)
	assert.WithinDuration(t, time.Now().Add(5*time.Second), gotDeadline, time.Second, "the bank call must have a deadline")
}

func TestAuthorize_declined(t *testing.T) {
	t.Parallel()

	authorizer := authorizerFunc(func(context.Context, bank.Request) (bank.Response, error) {
		return bank.Response{IsApproved: false, ResponseCode: "51"}, nil
	})

	rec, _ := post(t, authorizer, validBody)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"result":"declined","responseCode":"51"}`, rec.Body.String())
}

func TestAuthorize_errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		body       string
		authorizer server.Authorizer
		wantStatus int
		wantError  string
	}{
		{
			name:       "malformed body",
			body:       `{"pan":`,
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid request body",
		},
		{
			name: "request rejected by the bank's format",
			body: validBody,
			authorizer: authorizerFunc(func(context.Context, bank.Request) (bank.Response, error) {
				return bank.Response{}, errors.Join(bank.ErrInvalidRequest, errors.New("h2h: invalid pan (DE2)"))
			}),
			wantStatus: http.StatusBadRequest,
			wantError:  "bank: invalid request\nh2h: invalid pan (DE2)",
		},
		{
			name: "bank unavailable",
			body: validBody,
			authorizer: authorizerFunc(func(context.Context, bank.Request) (bank.Response, error) {
				return bank.Response{}, fmt.Errorf("%w: get h2h connection: no connections (online)", bank.ErrUnavailable)
			}),
			wantStatus: http.StatusServiceUnavailable,
			wantError:  "bank unavailable",
		},
		{
			name: "invalid bank response",
			body: validBody,
			authorizer: authorizerFunc(func(context.Context, bank.Request) (bank.Response, error) {
				return bank.Response{}, errors.New("h2h sale response has rrn 000000000000, want 12JSWD232L1F")
			}),
			wantStatus: http.StatusBadGateway,
			wantError:  "bank request failed",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rec, logs := post(t, tc.authorizer, tc.body)

			assert.Equal(t, tc.wantStatus, rec.Code)
			var body struct {
				Error string `json:"error"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, tc.wantError, body.Error)
			assert.NotContains(t, logs, "3650788453316173", "the card number must never be logged")
		})
	}
}
