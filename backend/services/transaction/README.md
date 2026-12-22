# transaction

Service `transaction` charges a card for the items of a merchant's sale. It stores the charge as a `pending` transaction, asks the bank of the card to authorize it through that bank's bank-communication service (a card number starting with 3 or 4 belongs to Bank 1, with 5 to Bank 2) and sets it to `approved` or `declined` by the bank's decision, or to `declined` when the bank cannot be reached. Only the last four digits of the card number are stored. It also sums up the store's sales in a period.

## Configuration

Every variable is required; the service does not start if one is missing or has an invalid value.

| Variable | Local value | Meaning |
|---|---|---|
| `PORT` | `8083` | port of the HTTP API |
| `DATABASE_URL` | `postgres://sevenpay_admin:<password>@localhost:5433/sevenpay` | database with the `transaction` schema (`backend/docker/postgres/init`) |
| `JWT_SECRET` | same as in the account service | secret that verifies the merchant's token, at least 32 bytes |
| `BANK_COMMUNICATION_1_URL` | `http://localhost:8084` | base URL of the bank-communication service of Bank 1 |
| `BANK_COMMUNICATION_2_URL` | `http://localhost:8086` | base URL of the bank-communication service of Bank 2 |

## Running locally

Start Bank 1 and Bank 2 (each a bank simulator and a bank-communication instance) as described in `backend/services/bank-communication/README.md`, and the account service with the same `JWT_SECRET`. Then from this folder:

```
PORT=8083 DATABASE_URL=postgres://sevenpay_admin:<password>@localhost:5433/sevenpay \
JWT_SECRET=<secret> BANK_COMMUNICATION_1_URL=http://localhost:8084 \
BANK_COMMUNICATION_2_URL=http://localhost:8086 go run ./cmd/transaction
```

## API

`POST /api/transactions` needs a merchant's token and an `Idempotency-Key` header with a UUID. Send a request again with the same key only when its outcome is unknown (a connection error, 500 or a `pending` transaction); after a final answer, `approved`, `declined` or any 400, the next attempt gets a new key. Amounts are in cents and `expiry` is YYMM; the service adds up the items into the amount.

```
TOKEN=$(curl -s localhost:8082/api/auth/login \
  -d '{"username": "akovac", "password": "trgovac123"}' | jq -r .token)

curl -si localhost:8083/api/transactions \
  -H "Authorization: Bearer $TOKEN" -H "Idempotency-Key: $(uuidgen)" -d '{
  "pan": "3650788453316173", "expiry": "2812",
  "items": [{"code": "123456-7890", "unitPrice": 400, "quantity": 3},
            {"code": "AFF-32-423", "unitPrice": 99, "quantity": 1}]}'
```

The response is the transaction. A declined one also has a `declineReason`: `issuer_declined` when the bank declined it, `bank_unavailable` when the bank could not be reached or gave no valid answer within 8 s, `unknown_bank` when the card belongs to no bank, so none was asked:

```
{"id": "019…", "merchantId": 1, "amount": 1299, "status": "approved", "bank": "bank1",
 "cardLast4": "6173", "createdAt": "…", "updatedAt": "…"}
```

| Status | Body | When |
|---|---|---|
| 201 | the transaction, header `Location: /api/transactions/{id}` | the charge is approved or declined (`status`, `declineReason`) |
| 200 | the stored transaction, `approved`, `declined` or still `pending` | a charge with this `Idempotency-Key` was already made; the bank is not asked again |
| 400 | `{"field": "…", "error": "required" \| "invalid" \| "too_large"}` | the `Idempotency-Key`, `pan`, `expiry` or `items` is missing or invalid; nothing is stored |
| 400 | `{"error": "invalid request body"}` | the body is not valid JSON |
| 400 | `{"error": "request not accepted by the bank"}` | the request does not fit the bank's format; the transaction stays `pending` |
| 401 | `{"error": "missing or invalid token"}` | no valid token |
| 403 | `{"error": "forbidden"}` | the user is not a merchant |
| 500 | `{"error": "charge failed"}` | any other error, such as the database |

### Transaction list

`GET /api/transactions` needs a merchant's token and returns the transactions of the whole store, of all merchants, the newest first, including the `pending` ones. Each has the same fields as the response of a charge. With no transactions the response is `[]`:

```
curl -s localhost:8083/api/transactions -H "Authorization: Bearer $TOKEN"
```

| Status | Body | When |
|---|---|---|
| 200 | an array of transactions | the user is a merchant and the database answers |
| 401 | `{"error": "missing or invalid token"}` | no valid token |
| 403 | `{"error": "forbidden"}` | the user is not a merchant |
| 500 | `{"error": "list transactions failed"}` | any other error, such as the database |

### Transaction details

`GET /api/transactions/{id}` needs a merchant's token and returns one transaction of the store, of any merchant. It has the fields of the response of a charge and `idempotencyKey`:

```
curl -s localhost:8083/api/transactions/$ID -H "Authorization: Bearer $TOKEN"
```

| Status | Body | When |
|---|---|---|
| 200 | the transaction | it exists |
| 400 | `{"field": "id", "error": "invalid"}` | the id is not a UUID |
| 401 | `{"error": "missing or invalid token"}` | no valid token |
| 403 | `{"error": "forbidden"}` | the user is not a merchant |
| 404 | `{"error": "transaction not found"}` | no transaction has the id |
| 500 | `{"error": "get transaction failed"}` | any other error, such as the database |

### Sales total

`GET /api/sales/total?from=…&to=…` needs a merchant's token and returns the sales of the whole store, of all merchants, in the period: transactions created at or after `from` and before `to`. Both are RFC 3339 times with an offset, such as `2026-11-03T00:00:00+01:00`; to include a whole last day, `to` is the start of the next day. In a URL the `+` of the offset is sent as `%2B`.

```
curl -s localhost:8083/api/sales/total \
  -G --data-urlencode "from=2026-11-03T00:00:00+01:00" --data-urlencode "to=2026-11-06T00:00:00+01:00" \
  -H "Authorization: Bearer $TOKEN"
```

`total` is the sum of the approved transactions in cents; declined ones are only counted. With no transactions in the period every value is 0:

```
{"total": 1170, "approvedCount": 2, "declinedCount": 2}
```

| Status | Body | When |
|---|---|---|
| 200 | the sales total | the period is valid |
| 400 | `{"field": "from" \| "to", "error": "required" \| "invalid"}` | `from` or `to` is missing or not an RFC 3339 time, or `to` is not after `from` |
| 401 | `{"error": "missing or invalid token"}` | no valid token |
| 403 | `{"error": "forbidden"}` | the user is not a merchant |
| 500 | `{"error": "sales total failed"}` | any other error, such as the database |

## Known limitation

A charge declined as `bank_unavailable` after it was sent to the bank may still be approved by the bank later. To keep the services simple, it is not reversed; for Bank 1, bank-communication logs such a late response, see its README.
