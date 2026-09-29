package dto

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CreateLedgerEntry struct {
	LedgerTransactionID uuid.UUID       `json:"ledger_transaction_id"`
	AccountType         string          `json:"account_type"`
	AccountID           uuid.UUID       `json:"account_id"`
	EntryType           string          `json:"entry_type"`
	Amount              decimal.Decimal `json:"amount"`
	Currency            string          `json:"currency"`
}

type CreateLedgerTransaction struct{
	Type           string    `json:"type"`
	ReferenceID    string    `json:"reference_id"`
}