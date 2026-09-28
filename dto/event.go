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
	EventID   uuid.UUID                `json:"event_id"`
	EventType string                   `json:"event_type"`
	Payload   *CreateBankAccountRequest `json:"payload"`
}

type BankAccountCreatedEvent struct {
	EventID        uuid.UUID `json:"event_id"`
	RequestEventID uuid.UUID `json:"request_event_id"`
	AccountID      uuid.UUID `json:"account_id"`
}
