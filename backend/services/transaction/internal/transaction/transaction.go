// Package transaction charges a card for a merchant's sale and keeps the charge as a transaction.
package transaction

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"
)

// Status is the state of a transaction.
type Status string

// The statuses a transaction can have.
const (
	StatusPending  Status = "pending"
	StatusApproved Status = "approved"
	StatusDeclined Status = "declined"
)

// DeclineReason is why a transaction was declined. It is empty for a transaction that is not declined.
type DeclineReason string

const (
	// DeclineReasonIssuerDeclined means the bank declined the charge.
	DeclineReasonIssuerDeclined DeclineReason = "issuer_declined"
	// DeclineReasonBankUnavailable means the bank could not be reached or did not answer in time, so the charge was
	// not made. A bank that got the charge but answered too late may still approve it; such a charge is not reversed.
	DeclineReasonBankUnavailable DeclineReason = "bank_unavailable"
)

// Bank is the bank that charges the card of a transaction.
type Bank string

// Bank1 is the only bank, so every card is charged through it.
const Bank1 Bank = "bank1"

// Amount is an amount of money in euro cents, so 12.99 EUR is 1299.
type Amount int64

// Transaction is a charge stored in the database.
type Transaction struct {
	ID            uuid.UUID
	MerchantID    int
	Amount        Amount
	Status        Status
	DeclineReason DeclineReason
	Bank          Bank
	CardLast4     string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// PendingTransaction is a new charge with the items of the sale.
type PendingTransaction struct {
	IdempotencyKey uuid.UUID
	MerchantID     int
	Amount         Amount
	Bank           Bank
	CardLast4      string
	Items          []Item
}

// Repository stores and updates transactions. It must be safe for concurrent use.
type Repository interface {
	// CreateOrGet stores a new pending transaction and reserves its items.
	// If a transaction with the same idempotency key is already stored,
	// it returns that transaction without reserving the items again.
	// It returns ErrInsufficientStock if the requested stock is unavailable.
	CreateOrGet(ctx context.Context, t PendingTransaction) (tx Transaction, created bool, err error)

	// Approve changes a pending transaction to approved and deducts
	// the reserved quantities from stock in the same database transaction.
	// It fails if the transaction is not pending.
	Approve(ctx context.Context, id uuid.UUID) (Transaction, error)

	// Decline changes a pending transaction to declined with the reason
	// and releases its stock reservations.
	// It fails if the transaction is not pending.
	Decline(ctx context.Context, id uuid.UUID, reason DeclineReason) (Transaction, error)
}

var (
	// ErrBankInvalidRequest is returned when the bank does not accept the format of the request, so nothing was
	// charged.
	ErrBankInvalidRequest = errors.New("transaction: request does not fit the bank's format")

	// ErrBankDeclined is returned by an Authorizer when the bank declines the payment.
	ErrBankDeclined = errors.New("transaction: the bank declined the charge")

	// ErrInsufficientStock is returned when the requested article quantities are not available.
	ErrInsufficientStock = errors.New("transaction: insufficient stock")
)

// ValidationError is returned when a field of a charge request is invalid. Field is the name of the field and Code
// is "required", "invalid" or "too_large". The error never contains the field's value.
type ValidationError struct {
	Field string
	Code  string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("transaction: %s %s", e.Field, e.Code)
}
