package simulator

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDeclineReason(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.December, 17, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name   string
		pan    string
		expiry string
		amount int64
		want   string
	}{
		{name: "expires this month", pan: "5555555555554444", expiry: "2612", amount: 1299, want: ""},
		{name: "expired last month", pan: "5555555555554444", expiry: "2611", amount: 1299, want: reasonExpiredCard},
		{name: "declined card", pan: httpDeclinedPAN, expiry: "2812", amount: 1299, want: reasonDoNotHonor},
		{name: "largest amount", pan: "5555555555554444", expiry: "2812", amount: approvalLimit, want: ""},
		{name: "amount too large", pan: "5555555555554444", expiry: "2812", amount: approvalLimit + 1,
			want: reasonInsufficientFunds},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			sale := httpSale{PAN: tc.pan, Expiry: tc.expiry, Amount: tc.amount}

			assert.Equal(t, tc.want, declineReason(sale, now))
		})
	}
}
