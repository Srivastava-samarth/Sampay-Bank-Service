package dto

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CreateTrasferRequest struct {
	EventID           uuid.UUID       `json:"event_id" binding:"required"`
	ReferenceID       string          `json:"reference_id" binding:"required"`
	SenderAccountID   uuid.UUID       `json:"sender_account_id" binding:"required"`
	ReceiverAccountID uuid.UUID       `json:"receiver_account_id" binding:"required"`
	Amount            decimal.Decimal `json:"amount" binding:"required"`
	Currency          string          `json:"currency" binding:"required"`
	TransferType      string          `json:"transfer_type" binding:"required"`
}

type CreateTransferWorkflowResponse struct {
	EventID         uuid.UUID `json:"event_id"`
	TransferID      uuid.UUID `json:"transfer_id"`
	OutboundEventID uuid.UUID `json:"outbound_event_id"`
	Status          string    `json:"status"`
}
