package simulator

import (
	"time"

	"sevenpay/backend/libs/h2h"
)

const (
	// declinedPANBank1 and declinedPANBank2 are test cards the banks never approve, one for each bank. They pass the
	// Luhn check, so they get through the transaction service to the bank.
	declinedPANBank1 = "4000000000000002"
	declinedPANBank2 = "5000000000000009"
	// approvalLimit is the largest sale approved, in cents. The simulator keeps no accounts, so a larger sale is
	// declined as if the card had no funds.
	approvalLimit = 10_000
)

// authorize decides a sale the way a bank would and returns its response code (DE39). Both banks use it, so they
// decide by the same rules and answer with the same codes.
func authorize(pan, expiry string, amount int64, now time.Time) string {
	switch {
	case expiry < now.Format("0601"):
		return h2h.CodeExpiredCard
	case pan == declinedPANBank1 || pan == declinedPANBank2:
		return h2h.CodeDoNotHonor
	case amount > approvalLimit:
		return h2h.CodeInsufficientFunds
	}

	return h2h.CodeApproved
}
