package transaction

import "strings"

// BankRoute says which cards belong to a bank and how to ask that bank to authorize a payment.
type BankRoute struct {
	Bank       Bank
	Prefixes   []string // the card number of the bank's cards starts with one of these
	Authorizer Authorizer
}

// bankOf returns the route of the bank the card belongs to, or false when the card belongs to none of the banks.
func bankOf(card Card, banks []BankRoute) (BankRoute, bool) {
	for _, b := range banks {
		for _, prefix := range b.Prefixes {
			if strings.HasPrefix(card.PAN(), prefix) {
				return b, true
			}
		}
	}

	return BankRoute{}, false
}
