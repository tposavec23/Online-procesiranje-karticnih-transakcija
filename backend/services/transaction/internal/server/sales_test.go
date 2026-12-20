package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sevenpay/backend/libs/auth"
	"sevenpay/backend/services/transaction/internal/transaction"
)

// salesTotal asks for the sales total as the user with the query parameters from and to; an empty value leaves the
// parameter out.
func (a api) salesTotal(t *testing.T, user auth.User, from, to string) *httptest.ResponseRecorder {
	t.Helper()

	query := url.Values{}
	if from != "" {
		query.Set("from", from)
	}
	if to != "" {
		query.Set("to", to)
	}
	token, err := a.tokens.Issue(user)
	require.NoError(t, err)
	r := httptest.NewRequest(http.MethodGet, "/api/sales/total?"+query.Encode(), nil)
	r.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, r)

	return rec
}

const (
	periodFrom = "2026-11-03T00:00:00+01:00"
	periodTo   = "2026-11-06T00:00:00+01:00"
)

func TestSalesTotal(t *testing.T) {
	t.Parallel()

	// The bank declines every charge over 20.00 EUR.
	a := newAPI(t, func(_ context.Context, authorization transaction.Authorization) error {
		if authorization.Amount > 2000 {
			return transaction.ErrBankDeclined
		}
		return nil
	})
	declinedBody := `{"pan":"3650788453316173","expiry":"2705","items":[{"code":"AFF-32-423","unitPrice":3000,"quantity":1}]}`
	otherMerchant := auth.User{ID: 8, Role: auth.RoleMerchant}
	require.Equal(t, http.StatusCreated, a.charge(t, merchant, uuid.New().String(), validBody).Code)
	require.Equal(t, http.StatusCreated, a.charge(t, merchant, uuid.New().String(), validBody).Code)
	require.Equal(t, http.StatusCreated, a.charge(t, merchant, uuid.New().String(), declinedBody).Code)
	require.Equal(t, http.StatusCreated, a.charge(t, otherMerchant, uuid.New().String(), validBody).Code)

	rec := a.salesTotal(t, merchant, periodFrom, periodTo)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"total":3897,"approvedCount":3,"declinedCount":1}`, rec.Body.String(),
		"three approved charges of 12.99 EUR, the other merchant's included; the declined one is not in the total")
}

func TestSalesTotal_noSales(t *testing.T) {
	t.Parallel()

	a := newAPI(t, approve)

	rec := a.salesTotal(t, merchant, periodFrom, periodTo)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"total":0,"approvedCount":0,"declinedCount":0}`, rec.Body.String())
}

func TestSalesTotal_errors(t *testing.T) {
	t.Parallel()

	admin := auth.User{ID: 1, Role: auth.RoleAdmin}
	tests := []struct {
		name       string
		user       auth.User
		from, to   string
		wantStatus int
		wantBody   string
	}{
		{name: "not a merchant", user: admin, from: periodFrom, to: periodTo,
			wantStatus: http.StatusForbidden, wantBody: `{"error":"forbidden"}`},
		{name: "no from", user: merchant, from: "", to: periodTo,
			wantStatus: http.StatusBadRequest, wantBody: `{"field":"from","error":"required"}`},
		{name: "invalid from", user: merchant, from: "03.11.2026.", to: periodTo,
			wantStatus: http.StatusBadRequest, wantBody: `{"field":"from","error":"invalid"}`},
		{name: "no to", user: merchant, from: periodFrom, to: "",
			wantStatus: http.StatusBadRequest, wantBody: `{"field":"to","error":"required"}`},
		{name: "from after to", user: merchant, from: periodTo, to: periodFrom,
			wantStatus: http.StatusBadRequest, wantBody: `{"field":"to","error":"invalid"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			a := newAPI(t, approve)

			rec := a.salesTotal(t, tc.user, tc.from, tc.to)

			assert.Equal(t, tc.wantStatus, rec.Code)
			assert.JSONEq(t, tc.wantBody, rec.Body.String())
		})
	}
}
