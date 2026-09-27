package database

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Transfer struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	EventID     uuid.UUID `gorm:"type:uuid;not null;uniqueIndex"`
	ReferenceID string    `gorm:"type:varchar(100);not null;uniqueIndex"`

	SenderAccountID   uuid.UUID `gorm:"type:uuid;not null;index"`
	ReceiverAccountID uuid.UUID `gorm:"type:uuid;not null;index"`

	Amount       decimal.Decimal `gorm:"type:numeric(20,2);not null"`
	Currency     string          `gorm:"type:varchar(10);not null"`
	Status       string          `gorm:"type:varchar(50);not null;default:pending"`
	TransferType string          `gorm:"type:varchar(50);not null"`

	FailureReason *string   `gorm:"type:text"`
	CreatedAt     time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt     time.Time `gorm:"not null;default:CURRENT_TIMESTAMP"`
}

func (Transfer) TableName() string {
	return "transfers"
}
