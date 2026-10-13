package database

import (
	"sampay-bank/constants"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type BankAccount struct {
    ID            uuid.UUID                   `json:"id" gorm:"type:uuid;primaryKey"`
    AccountNumber string                      `json:"account_number" gorm:"type:varchar(50);not null"`
    AccountName   string                      `json:"account_name" gorm:"type:varchar(255);not null"`
    BankName      string                      `json:"bank_name" gorm:"type:varchar(255);not null"`
    IFSCCode      string                      `json:"ifsc_code" gorm:"type:varchar(20);not null"`
    AccountType   string                      `json:"account_type" gorm:"type:varchar(50);not null"`
    Balance       decimal.Decimal             `json:"balance" gorm:"type:numeric(20,2);not null;default:1000"`
    Status        constants.BankAccountStatus `json:"status" gorm:"type:varchar(50);not null;default:active"`
    CreatedAt     time.Time                   `json:"created_at" gorm:"not null;default:CURRENT_TIMESTAMP"`
    UpdatedAt     time.Time                   `json:"updated_at" gorm:"not null;default:CURRENT_TIMESTAMP"`
}

func (BankAccount) TableName() string {
	return "bank_accounts"
}
