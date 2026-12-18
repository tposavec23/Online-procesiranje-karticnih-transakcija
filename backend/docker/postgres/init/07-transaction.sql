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

CREATE TABLE transaction.transaction_item (
    transaction_id uuid NOT NULL
        REFERENCES transaction.transactions (id),
    article_id integer NOT NULL
        REFERENCES catalogue.article (article_id),
    quantity integer NOT NULL CHECK (quantity > 0),

    PRIMARY KEY (transaction_id, article_id)
);

CREATE INDEX transaction_item_article_idx
    ON transaction.transaction_item (article_id);