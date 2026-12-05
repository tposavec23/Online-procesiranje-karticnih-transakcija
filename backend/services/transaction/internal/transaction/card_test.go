package transaction_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sevenpay/backend/services/transaction/internal/transaction"
)

// examplePAN is the card number from the H2H specification's example.
const examplePAN = "3650788453316173"

func TestNewCard(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		pan    string
		expiry string
		last4  string
	}{
		{name: "example card", pan: examplePAN, expiry: "2705", last4: "6173"},
		{name: "13 digits", pan: "4222222222222", expiry: "2712", last4: "2222"},
		{name: "19 digits", pan: "4000000000000000006", expiry: "2701", last4: "0006"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			card, err := transaction.NewCard(tc.pan, tc.expiry)

			require.NoError(t, err)
			assert.Equal(t, tc.pan, card.PAN())
			assert.Equal(t, tc.expiry, card.Expiry())
			assert.Equal(t, tc.last4, card.Last4())
		})
	}
}

func TestNewCard_invalid(t *testing.T) {
	t.Parallel()

	noPAN := transaction.ValidationError{Field: "pan", Code: "required"}
	invalidPAN := transaction.ValidationError{Field: "pan", Code: "invalid"}
	noExpiry := transaction.ValidationError{Field: "expiry", Code: "required"}
	invalidExpiry := transaction.ValidationError{Field: "expiry", Code: "invalid"}
	tests := []struct {
		name   string
		pan    string
		expiry string
		want   transaction.ValidationError
	}{
		{name: "no pan", pan: "", expiry: "2705", want: noPAN},
		{name: "letters", pan: "365078845331617a", expiry: "2705", want: invalidPAN},
		{name: "12 digits", pan: "422222222222", expiry: "2705", want: invalidPAN},
		{name: "20 digits", pan: "40000000000000000002", expiry: "2705", want: invalidPAN},
		{name: "wrong check digit", pan: "3650788453316174", expiry: "2705", want: invalidPAN},
		{name: "no expiry", pan: examplePAN, expiry: "", want: noExpiry},
		{name: "month 13", pan: examplePAN, expiry: "2713", want: invalidExpiry},
		{name: "expiry not digits", pan: examplePAN, expiry: "ab12", want: invalidExpiry},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := transaction.NewCard(tc.pan, tc.expiry)

			var verr *transaction.ValidationError
			require.ErrorAs(t, err, &verr)
			assert.Equal(t, tc.want, *verr)
		})
	}
}

func TestCard_masked(t *testing.T) {
	t.Parallel()

	card, err := transaction.NewCard(examplePAN, "2705")
	require.NoError(t, err)

	var logs bytes.Buffer
	slog.New(slog.NewJSONHandler(&logs, nil)).Info("charge", "card", card)

	for _, out := range []string{fmt.Sprint(card), fmt.Sprintf("%#v", card), logs.String()} {
		assert.Contains(t, out, "365078******6173")
		assert.NotContains(t, out, examplePAN)
		assert.NotContains(t, out, "2705", "the expiry date is left out")
	}
}

func TestCard_maskedInRequests(t *testing.T) {
	t.Parallel()

	card, err := transaction.NewCard(examplePAN, "2705")
	require.NoError(t, err)

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	logger.Info("charge", "request", transaction.ChargeRequest{Card: card})
	logger.Info("authorize", "authorization", transaction.Authorization{Card: card})

	assert.NotContains(t, logs.String(), examplePAN)
	assert.NotContains(t, logs.String(), "2705", "the expiry date is left out")
}
