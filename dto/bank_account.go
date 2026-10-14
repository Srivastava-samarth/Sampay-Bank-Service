package dto

import (
	models "sampay-bank/database/models"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CreateBankAccountRequest struct {
	AccountName string `json:"account_name"`
	AccountType string `json:"account_type"`
}

type CreateBankAccountResult struct {
	BankAccountID uuid.UUID
	OutboundEvent *models.Event
	EventID       uuid.UUID
}

type CreateWorkflowTransferResult struct {
	Transfer      *models.Transfer
	OutboundEvent *models.Event
	EventID       uuid.UUID
}

type CreateBankToBankTransferRequest struct {
	ReferenecID       uuid.UUID       `json:"reference_id" binding:"required"`
	SenderAccountID   uuid.UUID       `json:"sender_account_id" binding:"required"`
	ReceiverAccountID uuid.UUID       `json:"receiver_account_id" binding:"required"`
	Amount            decimal.Decimal `json:"amount" binding:"required"`
	Currency          string          `json:"currency" binding:"required"`
}

type CreateWalletToBankRequest struct {
	ReferenecID   uuid.UUID       `json:"reference_id" binding:"required"`
	WalletID      uuid.UUID       `json:"wallet_id" binding:"required"`
	BankAccountID uuid.UUID       `json:"bank_account_id" binding:"required"`
	Amount        decimal.Decimal `json:"amount" binding:"required"`
	Currency      string          `json:"currency" binding:"required"`
}

type CreateBankToWalletRequest struct {
	ReferenecID   uuid.UUID       `json:"reference_id" binding:"required"`
	WalletID      uuid.UUID       `json:"wallet_id" binding:"required"`
	BankAccountID uuid.UUID       `json:"bank_account_id" binding:"required"`
	Amount        decimal.Decimal `json:"amount" binding:"required"`
	Currency      string          `json:"currency" binding:"required"`
}

type WalletToBankResponse struct {
	OutboundEventID  uuid.UUID       `json:"outbound_event_id"`
	TransferID       uuid.UUID       `json:"transfer_id" binding:"required"`
	ReferenecID      string          `json:"reference_id" binding:"required"`
	RequestedEventID uuid.UUID       `json:"requested_event_id" binding:"required"`
	BankAccountID    uuid.UUID       `json:"bank_account_id" binding:"required"`
	Amount           decimal.Decimal `json:"amount" binding:"required"`
	Currency         string          `json:"currency" binding:"required"`
}

type VaultTopupRequest struct {
	ReferenecID uuid.UUID       `json:"reference_id" binding:"required"`
	VaultID    uuid.UUID       `json:"vault_id" binding:"required"`
	Amount     decimal.Decimal `json:"amount" binding:"required"`
	Currency   string          `json:"currency" binding:"required"`
}

type UpdateBankAccountStatusRequest struct{
	Status string `json:"status" binding:"required"`
}

type UpdateBankAccountBalanceRequest struct{
	Balance decimal.Decimal `json:"balance" binding:"required"`
}