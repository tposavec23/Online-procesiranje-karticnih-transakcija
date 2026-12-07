package transaction

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"uuid"
)

const (
	// storeTimeout is the deadline of storing a new transaction.
	storeTimeout = 2 * time.Second
	// bankTimeout is the deadline of a call to the bank-communication service, which waits up to 5 s for the bank.
	bankTimeout = 8 * time.Second
	// resultTimeout is the deadline of saving the bank's decision. It is separate from bankTimeout, so a late
	// decision is still saved.
	resultTimeout = 5 * time.Second
)

// Authorization is a payment the bank is asked to authorize.
type Authorization struct {
	Card   Card
	Amount Amount
	Items  []Item
}

// Authorizer asks a bank to authorize a payment. Authorize returns nil when the bank approves, an error wrapping
// ErrBankDeclined when the bank declines, an error wrapping ErrBankInvalidRequest when the bank does not accept the
// format of the request, and any other error when the bank could not be reached or did not give a valid answer in
// time. It must be safe for concurrent use.
type Authorizer interface {
	Authorize(ctx context.Context, a Authorization) error
}

// ChargeRequest is a merchant's request to charge a card for the items of a sale.
type ChargeRequest struct {
	MerchantID     int
	IdempotencyKey uuid.UUID
	Card           Card
	Items          []Item
}

// Service charges cards and keeps the transactions. It is safe for concurrent use.
type Service struct {
	repo       Repository
	authorizer Authorizer
	logger     *slog.Logger
}

// NewService returns a Service that stores transactions in repo and asks authorizer to authorize them. It logs to
// logger why a bank was unavailable.
func NewService(repo Repository, authorizer Authorizer, logger *slog.Logger) *Service {
	return &Service{repo: repo, authorizer: authorizer, logger: logger}
}

// Charge stores the charge as a pending transaction, asks the bank to authorize it and sets it to approved, or to
// declined when the bank declines or cannot be reached; a declined charge is not an error. If a transaction with the
// same idempotency key is already stored, it is returned and the bank is not asked again; created reports whether
// the transaction was stored now.
//
// Errors: a *ValidationError for invalid items; ErrBankInvalidRequest, after which the transaction stays pending; any
// other error comes from the repository.
func (s *Service) Charge(ctx context.Context, req ChargeRequest) (tx Transaction, created bool, err error) {
	total, err := totalAmount(req.Items)
	if err != nil {
		return Transaction{}, false, err
	}

	storeCtx, cancelStore := context.WithTimeout(ctx, storeTimeout)
	defer cancelStore()

	tx, created, err = s.repo.CreateOrGet(storeCtx, PendingTransaction{
		IdempotencyKey: req.IdempotencyKey,
		MerchantID:     req.MerchantID,
		Amount:         total,
		Bank:           Bank1,
		CardLast4:      req.Card.Last4(),
	})
	if err != nil {
		return Transaction{}, false, fmt.Errorf("store transaction: %w", err)
	}
	if !created {
		return tx, false, nil
	}

	// Once stored, the charge is finished even if the merchant's request is cancelled: the bank may approve it anyway.
	bankCtx, cancelBank := context.WithTimeout(context.WithoutCancel(ctx), bankTimeout)
	defer cancelBank()

	err = s.authorizer.Authorize(bankCtx, Authorization{Card: req.Card, Amount: total, Items: req.Items})

	resultCtx, cancelResult := context.WithTimeout(context.WithoutCancel(ctx), resultTimeout)
	defer cancelResult()

	// Known limitation, out of this project's scope: if saving fails after the bank has approved, the card is charged
	// but the transaction stays pending.
	switch {
	case err == nil:
		tx, err = s.repo.Approve(resultCtx, tx.ID)
	case errors.Is(err, ErrBankDeclined):
		tx, err = s.repo.Decline(resultCtx, tx.ID, DeclineReasonIssuerDeclined)
	case errors.Is(err, ErrBankInvalidRequest):
		return Transaction{}, false, fmt.Errorf("authorize transaction %s: %w", tx.ID, err)
	default:
		s.logger.Error("bank unavailable, transaction declined", "transaction_id", tx.ID, "amount", int64(tx.Amount),
			"card_last4", tx.CardLast4, "error", err)
		tx, err = s.repo.Decline(resultCtx, tx.ID, DeclineReasonBankUnavailable)
	}
	if err != nil {
		return Transaction{}, false, fmt.Errorf("save bank decision: %w", err)
	}

	return tx, true, nil
}
