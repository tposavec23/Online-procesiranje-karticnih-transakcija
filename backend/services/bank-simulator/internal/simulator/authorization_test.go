package simulator

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"sevenpay/backend/libs/h2h"
)

func TestAuthorize(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.December, 6, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name   string
		pan    string
		expiry string
		amount int64
		want   string
	}{
		{name: "expires this month", pan: "4242424242424242", expiry: "2612", amount: 1299, want: h2h.CodeApproved},
		{name: "expired last month", pan: "4242424242424242", expiry: "2611", amount: 1299, want: h2h.CodeExpiredCard},
		{name: "declined card", pan: declinedPANBank1, expiry: "2812", amount: 1299, want: h2h.CodeDoNotHonor},
		{name: "declined card of bank 2", pan: declinedPANBank2, expiry: "2812", amount: 1299, want: h2h.CodeDoNotHonor},
		{name: "largest amount", pan: "4242424242424242", expiry: "2812", amount: approvalLimit, want: h2h.CodeApproved},
		{name: "amount too large", pan: "4242424242424242", expiry: "2812", amount: approvalLimit + 1,
			want: h2h.CodeInsufficientFunds},
		{name: "expiry is checked first", pan: declinedPANBank1, expiry: "2611", amount: approvalLimit + 1,
			want: h2h.CodeExpiredCard},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, authorize(tc.pan, tc.expiry, tc.amount, now))
		})
	}
}
