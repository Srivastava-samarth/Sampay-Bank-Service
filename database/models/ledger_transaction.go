package database

import (
	"time"

	"github.com/google/uuid"
)

type LedgerTransaction struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	TransactionRef string    `gorm:"type:varchar(255);not null;uniqueIndex"`
	Type           string    `gorm:"type:varchar(50);not null"`
	ReferenceID    string    `gorm:"type:varchar(255);not null"`
	Status         string    `gorm:"type:varchar(50);not null;default:posted"`

	CreatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
}

func (LedgerTransaction) TableName() string {
	return "ledger_transactions"
}
