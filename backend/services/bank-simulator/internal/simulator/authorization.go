package simulator

import (
	"time"

	"sevenpay/backend/libs/h2h"
)

const (
	// declinedPAN is a test card the bank never approves. It passes the Luhn check, so it gets through the
	// transaction service to the bank.
	declinedPAN = "4000000000000002"
	// approvalLimit is the largest sale approved, in cents. The simulator keeps no accounts, so a larger sale is
	// declined as if the card had no funds.
	approvalLimit = 10_000
)

// authorize decides a sale the way a bank would and returns its response code (DE39).
func authorize(sale h2h.Sale, now time.Time) string {
	switch {
	case sale.Expiry < now.Format("0601"):
		return h2h.CodeExpiredCard
	case sale.PAN == declinedPAN:
		return h2h.CodeDoNotHonor
	case sale.Amount > approvalLimit:
		return h2h.CodeInsufficientFunds
	}

	return h2h.CodeApproved
}
