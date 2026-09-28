package dto

import "github.com/google/uuid"

type CreateBankAccountRequest struct {
	AccountName string `json:"account_name"`
	AccountType string `json:"account_type"`
}

type CreateBankAccountResult struct {
	BankAccountID  uuid.UUID
	EventID        uuid.UUID
	OutboundEventID uuid.UUID
}
