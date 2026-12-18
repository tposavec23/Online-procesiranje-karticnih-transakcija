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

	// bankTimeout is the deadline of a call to the bank-communication service.
	bankTimeout = 8 * time.Second

	// resultTimeout is the deadline of saving the bank's decision.
	resultTimeout = 5 * time.Second
)

// Authorization is a payment the bank is asked to authorize.
type Authorization struct {
	Card   Card
	Amount Amount
	Items  []Item
}

// Authorizer asks a bank to authorize a payment.
// It must be safe for concurrent use.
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

// Service charges cards and keeps the transactions.
// It is safe for concurrent use.
type Service struct {
	repo       Repository
	authorizer Authorizer
	logger     *slog.Logger
}

// NewService returns a Service that stores transactions in repo
// and asks authorizer to authorize them.
func NewService(repo Repository, authorizer Authorizer, logger *slog.Logger) *Service {
	return &Service{
		repo:       repo,
		authorizer: authorizer,
		logger:     logger,
	}
}

// Charge stores the charge as a pending transaction with reserved items,
// asks the bank to authorize it and saves the bank's decision.
// Repeated requests do not reserve stock or charge the card again.
func (s *Service) Charge(
	ctx context.Context,
	req ChargeRequest,
) (tx Transaction, created bool, err error) {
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
		Items:          req.Items,
	})

	if err != nil {
		return Transaction{}, false, fmt.Errorf("store transaction: %w", err)
	}

	if !created {
		if tx.Status == StatusDeclined &&
			tx.DeclineReason == DeclineReasonInvalidRequest {
			return Transaction{}, false, ErrBankInvalidRequest
		}

		return tx, false, nil
	}

	// Once stored, the charge is finished even if the merchant's request is cancelled.
	bankCtx, cancelBank := context.WithTimeout(
		context.WithoutCancel(ctx),
		bankTimeout,
	)
	defer cancelBank()

	err = s.authorizer.Authorize(bankCtx, Authorization{
		Card:   req.Card,
		Amount: total,
		Items:  req.Items,
	})

	resultCtx, cancelResult := context.WithTimeout(
		context.WithoutCancel(ctx),
		resultTimeout,
	)
	defer cancelResult()

	switch {
	case err == nil:
		// Approved payment permanently deducts the reserved stock.
		tx, err = s.repo.Approve(resultCtx, tx.ID)

		if err != nil {
			return Transaction{}, false,
				fmt.Errorf("save approved bank decision: %v", err)
		}

	case errors.Is(err, ErrBankDeclined):
		// A confirmed decline releases the stock reservation.
		tx, err = s.repo.Decline(
			resultCtx,
			tx.ID,
			DeclineReasonIssuerDeclined,
		)

	case errors.Is(err, ErrBankInvalidRequest):
		// The bank rejected the request format and no charge was made.
		// Mark the transaction as declined to release its reservation.
		_, saveErr := s.repo.Decline(
			resultCtx,
			tx.ID,
			DeclineReasonInvalidRequest,
		)

		if saveErr != nil {
			return Transaction{}, false,
				fmt.Errorf("save invalid request decision: %w", saveErr)
		}

		return Transaction{}, false,
			fmt.Errorf("authorize transaction %s: %w", tx.ID, err)

	default:
		// The payment outcome is unknown.
		// Keep the transaction pending and preserve its stock reservation.
		s.logger.Error("bank outcome unknown, transaction remains pending",
			"transaction_id", tx.ID,
			"amount", int64(tx.Amount),
			"card_last4", tx.CardLast4,
			"error", err,
		)

		return tx, true, nil
	}

	if err != nil {
		return Transaction{}, false,
			fmt.Errorf("save bank decision: %w", err)
	}

	return tx, true, nil
}
