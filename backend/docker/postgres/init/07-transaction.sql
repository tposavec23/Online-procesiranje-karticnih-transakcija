CREATE TABLE transaction.transactions (
    id              uuid          PRIMARY KEY DEFAULT uuidv7(),
    merchant_id     integer       NOT NULL,
    idempotency_key uuid          NOT NULL UNIQUE,
    amount          numeric(10,2) NOT NULL CHECK (amount > 0),
    status          text          NOT NULL DEFAULT 'pending'
                                  CHECK (status IN ('pending', 'approved', 'declined')),
    decline_reason  text,
    bank            text,
    card_last4      text          NOT NULL CHECK (card_last4 ~ '^[0-9]{4}$'),
    created_at      timestamptz   NOT NULL DEFAULT now(),
    updated_at      timestamptz   NOT NULL DEFAULT now()
);
