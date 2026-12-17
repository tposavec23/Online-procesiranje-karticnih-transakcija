package transaction

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBankOf(t *testing.T) {
	t.Parallel()

	banks := []BankRoute{
		{Bank: "bank1", Prefixes: []string{"3", "4"}},
		{Bank: "bank2", Prefixes: []string{"5"}},
	}
	tests := []struct {
		name  string
		pan   string
		bank  Bank
		known bool
	}{
		{name: "bank 1, starts with 3", pan: "3650788453316173", bank: "bank1", known: true},
		{name: "bank 1, starts with 4", pan: "4242424242424242", bank: "bank1", known: true},
		{name: "bank 2", pan: "5555555555554444", bank: "bank2", known: true},
		{name: "no bank", pan: "6011111111111117", bank: "", known: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			card, err := NewCard(tc.pan, "2812")
			require.NoError(t, err)

			route, known := bankOf(card, banks)

			assert.Equal(t, tc.known, known)
			assert.Equal(t, tc.bank, route.Bank)
		})
	}
}
