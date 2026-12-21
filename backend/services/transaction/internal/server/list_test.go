package server_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sevenpay/backend/libs/auth"
)

// list asks for the transactions as the user.
func (a api) list(t *testing.T, user auth.User) *httptest.ResponseRecorder {
	t.Helper()

	token, err := a.tokens.Issue(user)
	require.NoError(t, err)
	r := httptest.NewRequest(http.MethodGet, "/api/transactions", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, r)

	return rec
}

func TestList(t *testing.T) {
	t.Parallel()

	a := newAPI(t, approve)
	otherMerchant := auth.User{ID: 8, Role: auth.RoleMerchant}
	require.Equal(t, http.StatusCreated, a.charge(t, merchant, uuid.New().String(), validBody).Code)
	require.Equal(t, http.StatusCreated, a.charge(t, otherMerchant, uuid.New().String(), validBody).Code)

	rec := a.list(t, merchant)

	require.Equal(t, http.StatusOK, rec.Code)
	var list []struct {
		MerchantID int    `json:"merchantId"`
		Amount     int64  `json:"amount"`
		Status     string `json:"status"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &list))
	require.Len(t, list, 2, "the other merchant's transaction is included")
	assert.Equal(t, 8, list[0].MerchantID, "the newest first")
	assert.Equal(t, merchant.ID, list[1].MerchantID)
	assert.Equal(t, int64(1299), list[0].Amount)
	assert.Equal(t, "approved", list[0].Status)
}

func TestList_empty(t *testing.T) {
	t.Parallel()

	rec := newAPI(t, approve).list(t, merchant)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `[]`, rec.Body.String())
}

func TestList_notMerchant(t *testing.T) {
	t.Parallel()

	rec := newAPI(t, approve).list(t, auth.User{ID: 1, Role: auth.RoleAdmin})

	assert.Equal(t, http.StatusForbidden, rec.Code)
}

func TestList_repositoryError(t *testing.T) {
	t.Parallel()

	a := newAPI(t, approve)
	a.repo.listErr = errors.New("database is down")

	rec := a.list(t, merchant)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.JSONEq(t, `{"error":"list transactions failed"}`, rec.Body.String())
}
