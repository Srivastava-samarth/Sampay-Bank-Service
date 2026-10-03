package dto

import (
	"github.com/google/uuid"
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
type CreateBankToBankTransferEvent struct {
	EventID   uuid.UUID                        `json:"event_id" binding:"required"`
	EventType string                           `json:"event_type" binding:"required"`
	Payload   *CreateBankToBankTransferRequest `josn:"payload" binding:"required"`
}

type TransferCompletedEvent struct {
	EventID        uuid.UUID `json:"event_id"`
	RequestEventID uuid.UUID `json:"request_event_id"`
	TransferID     uuid.UUID `json:"transfer_id"`
}

type CreateWalletToBankCreditEvent struct {
	EventID   uuid.UUID                  `json:"event_id" binding:"required"`
	EventType string                     `json:"event_type" binding:"required"`
	Payload   *CreateWalletToBankRequest `josn:"payload" binding:"required"`
}

type TransferEventResponsePayload struct {
	EventID          uuid.UUID      `json:"event_id" binding:"required"`
	RequestedEventID uuid.UUID      `json:"requested_event_id"`
	TransferID       uuid.UUID      `json:"transfer_id"`
	EventType        string         `json:"event_type" binding:"required"`
	Payload          datatypes.JSON `json:"payload"`
}

type BankAccountEventResponsePayload struct {
	EventID          uuid.UUID      `json:"event_id" binding:"required"`
	RequestedEventID uuid.UUID      `json:"requested_event_id"`
	BankAccountID    uuid.UUID      `json:"bank_account_id"`
	Payload          datatypes.JSON `json:"payload"`
}

type BankAccountEventFailedResponsePayload struct {
	RequestedEventID uuid.UUID `json:"requested_event_id"`
	FailureReason    string    `json:"failure_reason" binding:"required"`
}

type TransferWorkflowEventResponsePayload struct {
	EventID          uuid.UUID      `json:"event_id" binding:"required"`
	RequestedEventID uuid.UUID      `json:"requested_event_id"`
	TransferID       uuid.UUID      `json:"transfer_id"`
	Payload          datatypes.JSON `json:"payload"`
}

type TransferWorkflowEventFailedResponsePayload struct {
	RequestedEventID uuid.UUID `json:"requested_event_id"`
	TransferID       uuid.UUID `json:"transfer_id"`
	FailureReason    string    `json:"failure_reason" binding:"required"`
}

type CreateBankToWalletDebitEvent struct {
	EventID   uuid.UUID                  `json:"event_id" binding:"required"`
	EventType string                     `json:"event_type" binding:"required"`
	Payload   *CreateBankToWalletRequest `josn:"payload" binding:"required"`
}

type CreateVaultTopupEvent struct {
	EventID   uuid.UUID `json:"event_id" binding:"required"`
	EventType string    `json:"event_type" binding:"required"`
	Payload   *VaultTopupRequest `json:"payload" binding:"required"`
}
