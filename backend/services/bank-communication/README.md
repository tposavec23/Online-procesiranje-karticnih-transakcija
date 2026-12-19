# bank-communication

Service `bank-communication` receives authorization requests from the transaction service over HTTP and forwards them to a bank. An instance talks to one bank, chosen by `BANK_PROTOCOL`: Bank 1 (Bank simulator 1) over the H2H protocol (ISO 8583 over TCP, see `backend/libs/h2h`), or Bank 2 (Bank simulator 2) over an HTTP API. Both banks decide by the same rules and answer with the same response codes.

## Configuration

The service does not start if a required variable is missing or has an invalid value.

| Variable | Local value | Meaning |
|---|---|---|
| `PORT` | `8084` | port of the HTTP API |
| `BANK_PROTOCOL` | `h2h` | bank of this instance: `h2h` for Bank 1, `http` for Bank 2 |
| `BANK_ADDR` | `localhost:8085` | address of the bank; for Bank 2 a URL, `http://localhost:8087` |
| `BANK_TID` | `TT000008` | only for Bank 1: terminal ID sent to the bank (DE41), 8 characters of `0-9 A-Z a-z _` |
| `BANK_MID` | `TMP000000000001` | only for Bank 1: merchant ID sent to the bank (DE42), 15 characters of `0-9 A-Z a-z _` |

## Running locally

Each bank is a bank simulator and an instance of this service. A simulator can be started before or after its bank-communication.

Bank 1, from `backend/services/bank-simulator`:

```
PORT=8085 BANK_PROTOCOL=h2h go run ./cmd/bank-simulator
```

and from this folder:

```
PORT=8084 BANK_PROTOCOL=h2h BANK_ADDR=localhost:8085 \
BANK_TID=TT000008 BANK_MID=TMP000000000001 go run ./cmd/bank-communication
```

Bank 2, from `backend/services/bank-simulator`:

```
PORT=8087 BANK_PROTOCOL=http go run ./cmd/bank-simulator
```

and from this folder:

```
PORT=8086 BANK_PROTOCOL=http BANK_ADDR=http://localhost:8087 go run ./cmd/bank-communication
```

With Docker, `docker compose --profile all up -d --build` in `backend/` starts both banks.

## API

`POST /api/authorizations`, amounts in cents, `expiry` as YYMM:

```
curl -s localhost:8084/api/authorizations -d '{
  "pan": "3650788453316173", "expiry": "2812", "amount": 1299,
  "items": [{"code": "123456-7890", "unitPrice": 400, "quantity": 3},
            {"code": "AFF-32-423", "unitPrice": 99, "quantity": 1}]}'
```

| Status | Body | When |
|---|---|---|
| 200 | `{"result": "approved", "responseCode": "00", "authCode": "AB12CD"}` | the bank approved the payment |
| 200 | `{"result": "declined", "responseCode": "51"}` | the bank declined the payment: every response code other than `00` |
| 400 | `{"error": "…"}` | the request is malformed or does not fit the bank's format |
| 503 | `{"error": "bank unavailable"}` | the bank cannot be reached or did not answer within 5 s |
| 502 | `{"error": "bank request failed"}` | the bank's answer was invalid |

## Known limitation

When a sale was sent but the bank did not answer within 5 s, the service reports the bank as unavailable, though the bank may still approve the sale. To keep the service simple, such a sale is not reversed. For Bank 1 a late approval is logged as an error with its RRN, so the charge can be found and refunded by hand; Bank 2 sends no late answer to log. Reversing it automatically (Void Sale 1420/1430 from the H2H specification) is not implemented.