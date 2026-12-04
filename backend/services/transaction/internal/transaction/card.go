package transaction

import (
	"fmt"
	"log/slog"
	"strings"
)

const (
	minPANLength = 13
	maxPANLength = 19
)

// Card is a card that passed the checks of NewCard. When it is printed or logged, the card number is masked and the
// expiry date is left out.
type Card struct {
	pan    string
	expiry string // YYMM
}

// NewCard returns the card, or a *ValidationError when the card number is not 13 to 19 digits with a valid check digit
// (Luhn) or the expiry date is not YYMM. Whether the card has expired is for the bank to decide.
func NewCard(pan, expiry string) (Card, error) {
	switch {
	case pan == "":
		return Card{}, &ValidationError{Field: "pan", Code: "required"}
	case !isValidPAN(pan):
		return Card{}, &ValidationError{Field: "pan", Code: "invalid"}
	case expiry == "":
		return Card{}, &ValidationError{Field: "expiry", Code: "required"}
	case !isValidExpiry(expiry):
		return Card{}, &ValidationError{Field: "expiry", Code: "invalid"}
	}

	return Card{pan: pan, expiry: expiry}, nil
}

// PAN returns the card number.
func (c Card) PAN() string {
	return c.pan
}

// Expiry returns the expiry date as YYMM.
func (c Card) Expiry() string {
	return c.expiry
}

// Last4 returns the last four digits of the card number, the only part that is stored.
func (c Card) Last4() string {
	return c.pan[len(c.pan)-4:]
}

// LogValue implements slog.LogValuer.
func (c Card) LogValue() slog.Value {
	return slog.StringValue(maskPAN(c.pan))
}

// String describes the card for fmt the same way LogValue does.
func (c Card) String() string {
	return fmt.Sprintf("Card{pan=%s}", maskPAN(c.pan))
}

// GoString is String, so that %#v does not print the card number either.
func (c Card) GoString() string {
	return c.String()
}

func isValidPAN(pan string) bool {
	return isDigits(pan) && len(pan) >= minPANLength && len(pan) <= maxPANLength && passesLuhn(pan)
}

func isDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}

	return true
}

// passesLuhn checks the card number with the Luhn algorithm.
//
// The last digit of every card number is a check digit computed from the other digits, so every real card number
// passes the check:
//
//  1. Going from the right, double every second digit; if the result is above 9, subtract 9.
//  2. Add up all the digits.
//  3. The sum must be divisible by 10.
//
// The check rejects a mistyped card number before the bank is asked.
func passesLuhn(pan string) bool {
	sum := 0
	for i := len(pan) - 1; i >= 0; i-- {
		digit := int(pan[i] - '0')
		if (len(pan)-i)%2 == 0 {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
	}

	return sum%10 == 0
}

func isValidExpiry(expiry string) bool {
	if len(expiry) != 4 || !isDigits(expiry) {
		return false
	}
	month := expiry[2:]

	return month >= "01" && month <= "12"
}

// maskPAN keeps the first six and last four digits, the most PCI DSS allows to be shown.
func maskPAN(pan string) string {
	if len(pan) < minPANLength {
		return strings.Repeat("*", len(pan))
	}

	return pan[:6] + strings.Repeat("*", len(pan)-10) + pan[len(pan)-4:]
}
