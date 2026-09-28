package database

import (
	"sampay-bank/constants"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type BankAccount struct {
	ID            uuid.UUID                   `gorm:"type:uuid;primaryKey"`
	AccountNumber string                      `gorm:"type:varchar(50);not null"`
	AccountName   string                      `gorm:"type:varchar(255);not null"`
	BankName      string                      `gorm:"type:varchar(255);not null"`
	IFSCCode      string                      `gorm:"type:varchar(20);not null"`
	AccountType   string                      `gorm:"type:varchar(50);not null"`
	Balance       decimal.Decimal             `gorm:"type:numeric(20,2);not null;default:1000"`
	Status        constants.BankAccountStatus `gorm:"type:varchar(50);not null;default:active"`
	CreatedAt     time.Time                   `gorm:"not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt     time.Time                   `gorm:"not null;default:CURRENT_TIMESTAMP"`
}

func (BankAccount) TableName() string {
	return "bank_accounts"
}
