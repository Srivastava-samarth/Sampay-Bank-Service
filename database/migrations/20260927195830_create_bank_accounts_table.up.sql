BEGIN;

CREATE TABLE bank_accounts (
    id UUID PRIMARY KEY,
    account_number VARCHAR(50) NOT NULL,
    account_name VARCHAR(255) NOT NULL,
    bank_name VARCHAR(255) NOT NULL,
    ifsc_code VARCHAR(20) NOT NULL,
    account_type VARCHAR(50) NOT NULL,
    balance NUMERIC(20, 2) NOT NULL DEFAULT 1000,
    status VARCHAR(50) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT uq_bank_accounts_bank_account
        UNIQUE (bank_name, account_number),

    CONSTRAINT chk_bank_accounts_balance
        CHECK (balance >= 1000)
);

COMMIT;