package dto

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
)

type CreateEventRequest struct {
	EventID   uuid.UUID      `json:"event_id"`
	EventType string         `json:"event_type"`
	Direction string         `json:"direction"`
	Payload   datatypes.JSON `json:"payload"`
	Status    string         `json:"status"`
}

type CreateBankAccountEvent struct {
	EventID   uuid.UUID                 `json:"event_id"`
	EventType string                    `json:"event_type"`
	Payload   *CreateBankAccountRequest `json:"payload"`
}

type BankAccountCreatedEvent struct {
	EventID        uuid.UUID `json:"event_id"`
	RequestEventID uuid.UUID `json:"request_event_id"`
	AccountID      uuid.UUID `json:"account_id"`
}

type CreateBankToBankTransferRequest struct {
	ReferenecID       uuid.UUID       `json:"reference_id" binding:"required"`
	SenderAccountID   uuid.UUID       `json:"sender_account_id" binding:"required"`
	ReceiverAccountID uuid.UUID       `json:"receiver_account_id" binding:"required"`
	Amount            decimal.Decimal `json:"amount" binding:"required"`
	Currency          string          `json:"currency" binding:"required"`
}

type CreateBankToBankTransferEvent struct {
	EventID   uuid.UUID                        `json:"event_id" binding:"required"`
	EventType string                           `json:"event_type" binding:"required"`
	Payload   *CreateBankToBankTransferRequest `josn:"payload" binding:"required"`
}

type BankToBankCompletedEvent struct {
	EventID        uuid.UUID `json:"event_id"`
	RequestEventID uuid.UUID `json:"request_event_id"`
	TransferID     uuid.UUID `json:"transfer_id"`
}
