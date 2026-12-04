package transaction

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTotalAmount(t *testing.T) {
	t.Parallel()

	got, err := totalAmount([]Item{
		{Code: "123456-7890", UnitPrice: 400, Quantity: 3},
		{Code: "AFF-32-423", UnitPrice: 99, Quantity: 1},
	})

	require.NoError(t, err)
	assert.Equal(t, Amount(1299), got)
}

func TestTotalAmount_invalid(t *testing.T) {
	t.Parallel()

	noItems := ValidationError{Field: "items", Code: "required"}
	invalid := ValidationError{Field: "items", Code: "invalid"}
	tooLarge := ValidationError{Field: "items", Code: "too_large"}
	tests := []struct {
		name  string
		items []Item
		want  ValidationError
	}{
		{name: "no items", items: nil, want: noItems},
		{name: "no code", items: []Item{{UnitPrice: 400, Quantity: 1}}, want: invalid},
		{name: "no price", items: []Item{{Code: "A", UnitPrice: 0, Quantity: 1}}, want: invalid},
		{name: "no quantity", items: []Item{{Code: "A", UnitPrice: 400, Quantity: 0}}, want: invalid},
		{
			name:  "over the limit",
			items: []Item{{Code: "A", UnitPrice: maxAmount, Quantity: 1}, {Code: "B", UnitPrice: 1, Quantity: 1}},
			want:  tooLarge,
		},
		{
			name:  "product overflows int64",
			items: []Item{{Code: "A", UnitPrice: math.MaxInt64 / 2, Quantity: 3}},
			want:  tooLarge,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := totalAmount(tc.items)

			var verr *ValidationError
			require.ErrorAs(t, err, &verr)
			assert.Equal(t, tc.want, *verr)
		})
	}
}
