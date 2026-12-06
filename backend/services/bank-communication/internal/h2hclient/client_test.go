package h2hclient_test

import (
	"context"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/moov-io/iso8583"
	"github.com/moov-io/iso8583-connection"
	"github.com/moov-io/iso8583-connection/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"sevenpay/backend/libs/h2h"
	"sevenpay/backend/services/bank-communication/internal/bank"
	"sevenpay/backend/services/bank-communication/internal/h2hclient"
)

const (
	tid = "TT000008"
	mid = "TMP000000000001"
)

// exampleRequest is the sale from the specification's example.
func exampleRequest() bank.Request {
	return bank.Request{
		PAN:    "3650788453316173",
		Expiry: "2705",
		Amount: 1299,
		Items: []bank.Item{
			{Code: "123456-7890", UnitPrice: 400, Quantity: 3},
			{Code: "AFF-32-423", UnitPrice: 99, Quantity: 1},
		},
	}
}

// startBank starts a bank that answers every sale with reply and reports the sales it receives.
// With a nil reply the bank never answers.
func startBank(t *testing.T, reply func(h2h.Sale) h2h.SaleResponse) (string, <-chan h2h.Sale) {
	t.Helper()

	received := make(chan h2h.Sale, 1)
	srv := server.New(h2h.Spec, h2h.ReadLength, h2h.WriteLength,
		connection.InboundMessageHandler(func(c *connection.Connection, msg *iso8583.Message) {
			sale, err := h2h.ParseSale(msg)
			assert.NoError(t, err)
			received <- sale
			if reply == nil {
				return
			}
			resp, err := reply(sale).Message()
			assert.NoError(t, err)
			assert.NoError(t, c.Reply(resp))
		}),
	)
	require.NoError(t, srv.Start("127.0.0.1:0"))
	t.Cleanup(srv.Close)

	return srv.Addr, received
}

func approve(sale h2h.Sale) h2h.SaleResponse {
	return h2h.SaleResponse{Sale: sale, AuthCode: "AB12CD", ResponseCode: h2h.CodeApproved}
}

func newClient(t *testing.T, addr string) *h2hclient.Client {
	t.Helper()

	client, err := h2hclient.New(addr, tid, mid, time.UTC, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, client.Close()) })

	return client
}

// closedAddr returns an address nothing listens on.
func closedAddr(t *testing.T) string {
	t.Helper()

	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := l.Addr().String()
	require.NoError(t, l.Close())

	return addr
}

func authorize(t *testing.T, client *h2hclient.Client, req bank.Request) (bank.Response, error) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	return client.Authorize(ctx, req)
}

func TestAuthorize_approved(t *testing.T) {
	t.Parallel()

	addr, received := startBank(t, approve)
	client := newClient(t, addr)

	resp, err := authorize(t, client, exampleRequest())

	require.NoError(t, err)
	assert.Equal(t, bank.Response{IsApproved: true, ResponseCode: "00", AuthCode: "AB12CD"}, resp)
	sale := <-received
	assert.Equal(t, "3650788453316173", sale.PAN)
	assert.Equal(t, "2705", sale.Expiry)
	assert.Equal(t, int64(1299), sale.Amount)
	assert.Equal(t, []h2h.Product{
		{Code: "123456-7890", UnitPrice: 400, Quantity: 3},
		{Code: "AFF-32-423", UnitPrice: 99, Quantity: 1},
	}, sale.Products)
	assert.Equal(t, tid, sale.TID)
	assert.Equal(t, mid, sale.MID)
	assert.Equal(t, int64(h2h.CurrencyEUR), sale.Currency)
}

func TestAuthorize_declined(t *testing.T) {
	t.Parallel()

	// 51 is a decline of the specification; 30 is a format error, which is declined too.
	for _, code := range []string{h2h.CodeInsufficientFunds, h2h.CodeFormatError} {
		t.Run(code, func(t *testing.T) {
			t.Parallel()

			addr, _ := startBank(t, func(sale h2h.Sale) h2h.SaleResponse {
				return h2h.SaleResponse{Sale: sale, ResponseCode: code}
			})
			client := newClient(t, addr)

			resp, err := authorize(t, client, exampleRequest())

			require.NoError(t, err)
			assert.Equal(t, bank.Response{IsApproved: false, ResponseCode: code}, resp)
		})
	}
}

func TestAuthorize_noResponse(t *testing.T) {
	t.Parallel()

	addr, _ := startBank(t, nil)
	client := newClient(t, addr)

	start := time.Now()
	_, err := authorize(t, client, exampleRequest())

	require.ErrorIs(t, err, connection.ErrSendTimeout)
	assert.Less(t, time.Since(start), 2*time.Second, "the call must end at the deadline of the context")
}

func TestAuthorize_invalidRequest(t *testing.T) {
	t.Parallel()

	client := newClient(t, closedAddr(t))
	req := exampleRequest()
	req.Items = nil

	_, err := authorize(t, client, req)

	require.ErrorIs(t, err, bank.ErrInvalidRequest, "an invalid request is rejected before the bank is called")
}

func TestAuthorize_noConnection(t *testing.T) {
	t.Parallel()

	client := newClient(t, closedAddr(t))

	_, err := authorize(t, client, exampleRequest())

	require.ErrorIs(t, err, connection.ErrNoConnections)
}

func TestAuthorize_differentRRN(t *testing.T) {
	t.Parallel()

	addr, _ := startBank(t, func(sale h2h.Sale) h2h.SaleResponse {
		sale.RRN = "000000000000"
		return approve(sale)
	})
	client := newClient(t, addr)

	_, err := authorize(t, client, exampleRequest())

	require.Error(t, err)
	assert.NotErrorIs(t, err, bank.ErrInvalidRequest)
}
