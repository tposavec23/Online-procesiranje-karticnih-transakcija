package simulator

import "time"

// httpDeclinedPAN is a test card Bank 2 never approves. It passes the Luhn check, so it gets through the
// transaction service to the bank.
const httpDeclinedPAN = "5000000000000009"

// The reasons Bank 2 gives for declining a sale.
const (
	reasonExpiredCard       = "expired_card"
	reasonDoNotHonor        = "do_not_honor"
	reasonInsufficientFunds = "insufficient_funds"
)

// httpSale is a sale sent to Bank 2 over its HTTP API.
type httpSale struct {
	PAN    string `json:"pan"`
	Expiry string `json:"expiry"` // YYMM
	Amount int64  `json:"amount"` // in cents
}

// declineReason decides a sale the way Bank 2 would. It returns why the sale is declined, or an empty string when
// it is approved.
func declineReason(sale httpSale, now time.Time) string {
	switch {
	case sale.Expiry < now.Format("0601"):
		return reasonExpiredCard
	case sale.PAN == httpDeclinedPAN:
		return reasonDoNotHonor
	case sale.Amount > approvalLimit:
		return reasonInsufficientFunds
	}

	return ""
}
