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
	stockTimeout  = 2 * time.Second
	// queryTimeout is the deadline of reading transactions or the sales total.
	queryTimeout = 2 * time.Second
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

// StockUpdater requests a stock decrease from the catalogue service.
type StockUpdater interface {
	DecreaseStock(ctx context.Context, transactionID uuid.UUID, items []Item) error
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
	repo         Repository
	banks        []BankRoute
	logger       *slog.Logger
	stockUpdater StockUpdater
}

// NewService returns a Service that stores transactions in repo and asks the bank of the card, one of banks, to
// authorize them. It updates stock through stockUpdater after an approved charge. It logs to logger why a bank
// was unavailable or a stock update failed.
func NewService(repo Repository, banks []BankRoute, logger *slog.Logger, stockUpdater StockUpdater) *Service {
	return &Service{repo: repo, banks: banks, logger: logger, stockUpdater: stockUpdater}
}

// Charge stores the charge as a pending transaction, asks the card's bank to authorize it and sets it to approved, or
// to declined when the bank declines or cannot be reached, or when the card belongs to no bank; a declined charge is
// not an error. If a transaction with the same idempotency key is already stored, it is returned and the bank is not
// asked again; created reports whether the transaction was stored now.
//
// Errors: a *ValidationError for invalid items; ErrBankInvalidRequest, after which the transaction stays pending; any
// other error comes from the repository.
func (s *Service) Charge(ctx context.Context, req ChargeRequest) (tx Transaction, created bool, err error) {
	total, err := totalAmount(req.Items)
	if err != nil {
		return Transaction{}, false, err
	}

	route, isKnown := bankOf(req.Card, s.banks)
	storeCtx, cancelStore := context.WithTimeout(ctx, storeTimeout)
	defer cancelStore()

	tx, created, err = s.repo.CreateOrGet(storeCtx, PendingTransaction{
		IdempotencyKey: req.IdempotencyKey,
		MerchantID:     req.MerchantID,
		Amount:         total,
		Bank:           route.Bank,
		CardLast4:      req.Card.Last4(),
	})
	if err != nil {
		return Transaction{}, false, fmt.Errorf("store transaction: %w", err)
	}
	if !created {
		return tx, false, nil
	}
	if !isKnown {
		return s.declineUnknownBank(ctx, tx.ID)
	}

	// Once stored, the charge is finished even if the merchant's request is cancelled: the bank may approve it anyway.
	bankCtx, cancelBank := context.WithTimeout(context.WithoutCancel(ctx), bankTimeout)
	defer cancelBank()

	err = route.Authorizer.Authorize(bankCtx, Authorization{Card: req.Card, Amount: total, Items: req.Items})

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

	if tx.Status == StatusApproved {
		s.decreaseStock(ctx, tx, req.Items)
	}

	return tx, true, nil
}

func (s *Service) decreaseStock(ctx context.Context, tx Transaction, items []Item) {
	stockCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), stockTimeout)
	defer cancel()

	if err := s.stockUpdater.DecreaseStock(stockCtx, tx.ID, items); err != nil {
		s.logger.Error("stock update failed", "transaction_id", tx.ID, "error", err)
	}
}

// declineUnknownBank declines a stored charge whose card belongs to none of the banks, so no bank is asked.
func (s *Service) declineUnknownBank(ctx context.Context, id uuid.UUID) (tx Transaction, created bool, err error) {
	resultCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), resultTimeout)
	defer cancel()

	tx, err = s.repo.Decline(resultCtx, id, DeclineReasonUnknownBank)
	if err != nil {
		return Transaction{}, false, fmt.Errorf("decline card of an unknown bank: %w", err)
	}

	return tx, true, nil
}

// SalesTotal sums up the transactions of all merchants created at or after from and before to: the total of the
// approved ones and the number of approved and declined ones.
//
// Errors: a *ValidationError with the field "to" when to is not after from; any other error comes from the
// repository.
func (s *Service) SalesTotal(ctx context.Context, from, to time.Time) (SalesTotal, error) {
	if !to.After(from) {
		return SalesTotal{}, &ValidationError{Field: "to", Code: "invalid"}
	}

	queryCtx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	total, err := s.repo.SalesTotal(queryCtx, from, to)
	if err != nil {
		return SalesTotal{}, fmt.Errorf("sales total: %w", err)
	}

	return total, nil
}

// List returns the transactions of all merchants, the newest first.
//
// Errors: any error comes from the repository.
func (s *Service) List(ctx context.Context) ([]Transaction, error) {
	queryCtx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	transactions, err := s.repo.List(queryCtx)
	if err != nil {
		return nil, fmt.Errorf("list transactions: %w", err)
	}

	return transactions, nil
}

// Get returns the transaction with the id, of any merchant.
//
// Errors: ErrNotFound if there is no such transaction; any other error comes from the repository.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (Transaction, error) {
	queryCtx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	tx, err := s.repo.Get(queryCtx, id)
	if err != nil {
		return Transaction{}, fmt.Errorf("get transaction: %w", err)
	}

	return tx, nil
}
