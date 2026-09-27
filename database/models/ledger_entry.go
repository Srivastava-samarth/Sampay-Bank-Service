package database

import (
    "time"

    "github.com/google/uuid"
    "github.com/shopspring/decimal"
)

type LedgerEntry struct {
    ID                  uuid.UUID       `gorm:"type:uuid;primaryKey"`
    LedgerTransactionID uuid.UUID       `gorm:"type:uuid;not null;index"`
    AccountType         string          `gorm:"type:varchar(50);not null"`
    AccountID           uuid.UUID       `gorm:"type:uuid;not null"`
    EntryType           string          `gorm:"type:varchar(20);not null"`
    Amount              decimal.Decimal `gorm:"type:numeric(20,2);not null"`
    Currency            string          `gorm:"type:varchar(10);not null"`
    CreatedAt           time.Time       `gorm:"not null;default:CURRENT_TIMESTAMP"`
}

func (LedgerEntry) TableName() string {
    return "ledger_entries"
}