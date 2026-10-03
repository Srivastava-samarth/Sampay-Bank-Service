BEGIN;

CREATE TABLE transfers (
    id UUID PRIMARY KEY,
    event_id UUID NOT NULL UNIQUE,
    reference_id VARCHAR(100) NOT NULL UNIQUE,

    sender_account_id UUID NOT NULL,
    receiver_account_id UUID NOT NULL,

    amount NUMERIC(20, 2) NOT NULL,
    currency VARCHAR(10) NOT NULL,

    status VARCHAR(50) NOT NULL DEFAULT 'pending',

    transfer_type VARCHAR(50) NOT NULL,

    failure_reason TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMPTZ,

    CONSTRAINT chk_transfers_amount
        CHECK (amount > 0),

    CONSTRAINT chk_transfers_different_accounts
        CHECK (sender_account_id <> receiver_account_id)

    CHECK (
        sender_account_id IN (SELECT id FROM bank_accounts)
        OR receiver_account_id IN (SELECT id FROM bank_accounts)
    )
);

CREATE INDEX idx_transfers_sender_account_id
    ON transfers(sender_account_id);

CREATE INDEX idx_transfers_receiver_account_id
    ON transfers(receiver_account_id);

CREATE INDEX idx_transfers_status
    ON transfers(status);

CREATE INDEX idx_transfers_created_at
    ON transfers(created_at);

COMMIT;