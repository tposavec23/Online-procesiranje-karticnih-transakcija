// Package bank holds the authorization request sent to a bank and the bank's response. It does not
// depend on the protocol of any bank.
package bank

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
)

var (
	// ErrInvalidRequest is returned when a request does not fit the format of the bank's protocol,
	// so it is not sent. The text of an error wrapping it goes back to the caller, so it must never
	// contain card data.
	ErrInvalidRequest = errors.New("bank: invalid request")
	// ErrUnavailable is returned when the bank cannot be reached or does not answer in time. A
	// request that was sent may still be approved by the bank later.
	ErrUnavailable = errors.New("bank: unavailable")
)

// Item is one cart item of a request.
type Item struct {
	Code      string
	UnitPrice int64 // in cents
	Quantity  int64
}

// Request asks a bank to authorize a card payment. It is safe to log: the card number is masked.
type Request struct {
	PAN    string
	Expiry string // YYMM
	Amount int64  // in cents
	Items  []Item
}

// Response is the bank's decision on a request. ResponseCode is the bank's own code; AuthCode is set
// only when the payment is approved.
type Response struct {
	IsApproved   bool
	ResponseCode string
	AuthCode     string
}

// LogValue implements slog.LogValuer. It masks the card number and leaves out the expiry date.
func (r Request) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("pan", maskPAN(r.PAN)),
		slog.Int64("amount", r.Amount),
		slog.Int("items", len(r.Items)),
	)
}

// String describes the request for fmt (%v) the same way LogValue does.
func (r Request) String() string {
	return fmt.Sprintf("Request{pan=%s amount=%d items=%d}", maskPAN(r.PAN), r.Amount, len(r.Items))
}

// maskPAN keeps the first six and last four digits, the most PCI DSS allows to be shown. A number
// too short to hide anything in is masked completely.
func maskPAN(pan string) string {
	if len(pan) < 11 {
		return strings.Repeat("*", len(pan))
	}

	return pan[:6] + strings.Repeat("*", len(pan)-10) + pan[len(pan)-4:]
}
