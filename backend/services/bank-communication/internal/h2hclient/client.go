// Package h2hclient sends authorization requests to Bank 1 over its H2H (ISO 8583) protocol.
package h2hclient

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583-connection"

	"sevenpay/backend/libs/h2h"
	"sevenpay/backend/services/bank-communication/internal/bank"
)

const (
	connectTimeout   = time.Second
	reconnectWait    = 500 * time.Millisecond
	maxReconnectWait = 5 * time.Second
)

// Client sends sales to the bank over a pool of one persistent connection. It is safe for
// concurrent use.
type Client struct {
	pool     *connection.Pool
	tid      string
	mid      string
	location *time.Location
	trace    *trace
	logger   *slog.Logger
}

// New returns a client for the bank at addr, or an error if tid or mid does not have the format of
// the specification. It succeeds even when the bank is down, because the connection is retried in
// the background. The caller stops the client with Close.
func New(addr, tid, mid string, location *time.Location, logger *slog.Logger) (*Client, error) {
	if !isAlphanumeric(tid, 8) {
		return nil, errors.New("h2hclient: invalid terminal id (DE41): want 8 characters of 0-9 A-Z a-z _")
	}
	if !isAlphanumeric(mid, 15) {
		return nil, errors.New("h2hclient: invalid merchant id (DE42): want 15 characters of 0-9 A-Z a-z _")
	}

	factory := func(addr string) (*connection.Connection, error) {
		return connection.New(addr, h2h.Spec, h2h.ReadLength, h2h.WriteLength,
			connection.ConnectTimeout(connectTimeout),
			connection.ErrorHandler(func(err error) {
				logger.Warn("h2h connection", "error", err)
			}),
			connection.ConnectionEstablishedHandler(func(*connection.Connection) {
				logger.Info("h2h connection established", "addr", addr)
			}),
			connection.WithConnectionClosedHandler(func(*connection.Connection) {
				logger.Info("h2h connection closed", "addr", addr)
			}),
			connection.InboundMessageHandler(handleLateResponse(logger)),
		)
	}
	pool, err := connection.NewPool(factory, []string{addr},
		connection.PoolMinConnections(0),
		connection.PoolReconnectWait(reconnectWait),
		connection.PoolMaxReconnectWait(maxReconnectWait),
		connection.PoolErrorHandler(func(err error) {
			logger.Warn("h2h connection pool", "error", err)
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("create h2h connection pool: %w", err)
	}

	if err := pool.Connect(); err != nil {
		return nil, fmt.Errorf("connect h2h connection pool: %w", err)
	}

	return &Client{
		pool:     pool,
		tid:      tid,
		mid:      mid,
		location: location,
		trace:    newTrace(),
		logger:   logger,
	}, nil
}

// Authorize sends the request as a sale (1100) and returns the bank's decision (1110): only the
// response code 00 approves the payment, any other code declines it. It waits for the response until
// the deadline of ctx. An invalid request returns an error wrapping bank.ErrInvalidRequest; no
// connection or no response before the deadline returns an error wrapping bank.ErrUnavailable; any
// other error means the response was invalid.
func (c *Client) Authorize(ctx context.Context, req bank.Request) (bank.Response, error) {
	now := time.Now().In(c.location)
	sale := h2h.Sale{
		PAN:      req.PAN,
		Amount:   req.Amount,
		STAN:     c.trace.nextSTAN(),
		Time:     now.Format("150405"), // hhmmss
		Date:     now.Format("0102"),   // MMDD
		Expiry:   req.Expiry,
		RRN:      newRRN(),
		TID:      c.tid,
		MID:      c.mid,
		Currency: h2h.CurrencyEUR,
		Products: toProducts(req.Items),
	}
	msg, err := sale.Message()
	if err != nil {
		return bank.Response{}, fmt.Errorf("%w: %w", bank.ErrInvalidRequest, err)
	}

	conn, err := c.pool.Get()
	if err != nil {
		return bank.Response{}, fmt.Errorf("%w: get h2h connection: %w", bank.ErrUnavailable, err)
	}
	var sendOptions []connection.Option
	if deadline, ok := ctx.Deadline(); ok {
		sendOptions = append(sendOptions, connection.SendTimeout(time.Until(deadline)))
	}
	reply, err := conn.Send(msg, sendOptions...)
	if err != nil {
		return bank.Response{}, fmt.Errorf("%w: send h2h sale %s: %w", bank.ErrUnavailable, sale.RRN, err)
	}

	resp, err := h2h.ParseSaleResponse(reply)
	if err != nil {
		return bank.Response{}, fmt.Errorf("read h2h sale response %s: %w", sale.RRN, err)
	}
	// moov pairs a response with its request by STAN; RRN, the reference of the sale, is checked here.
	if resp.RRN != sale.RRN {
		return bank.Response{}, fmt.Errorf("h2h sale response has rrn %s, want %s", resp.RRN, sale.RRN)
	}
	switch resp.ResponseCode {
	case h2h.CodeApproved:
		c.logger.Info("h2h sale approved", "sale", resp)
	case h2h.CodeDoNotHonor, h2h.CodeInsufficientFunds, h2h.CodeExpiredCard,
		h2h.CodeExceedsAmountLimit, h2h.CodeExceedsFrequencyLimit:
		c.logger.Info("h2h sale declined", "sale", resp)
	default:
		// Format error (30) or a code the specification does not list: nothing was charged, but one side has a bug.
		c.logger.Warn("h2h sale declined with an unexpected response code", "sale", resp)
	}

	isApproved := resp.ResponseCode == h2h.CodeApproved

	return bank.Response{IsApproved: isApproved, ResponseCode: resp.ResponseCode, AuthCode: resp.AuthCode}, nil
}

// handleLateResponse logs a response that arrives after its sale has timed out. The sale was already
// reported as bank unavailable, so a late approval means the card was charged and the money must be
// refunded by hand.
func handleLateResponse(logger *slog.Logger) func(*connection.Connection, *iso8583.Message) {
	return func(_ *connection.Connection, msg *iso8583.Message) {
		resp, err := h2h.ParseSaleResponse(msg)
		if err != nil {
			logger.Warn("unexpected h2h message", "error", err)
			return
		}
		if resp.ResponseCode == h2h.CodeApproved {
			logger.Error("late h2h sale approval, refund it by hand", "sale", resp)
			return
		}
		logger.Warn("late h2h sale response", "sale", resp)
	}
}

// Close stops reconnecting and closes the connection, waiting for sales in progress. Errors while
// closing go to the pool's error handler.
func (c *Client) Close() error {
	return c.pool.Close()
}

// isAlphanumeric reports whether s has exactly length characters of the specification's "an" type.
func isAlphanumeric(s string, length int) bool {
	if len(s) != length {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isAllowed := c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c == '_'
		if !isAllowed {
			return false
		}
	}

	return true
}

func toProducts(items []bank.Item) []h2h.Product {
	products := make([]h2h.Product, 0, len(items))
	for _, it := range items {
		products = append(products, h2h.Product{Code: it.Code, UnitPrice: it.UnitPrice, Quantity: it.Quantity})
	}

	return products
}
