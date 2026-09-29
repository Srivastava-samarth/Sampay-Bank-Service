package repository

import (
	"context"
	"errors"
	"sampay-bank/constants"
	models "sampay-bank/database/models"
	"sampay-bank/dto"
	"sampay-bank/utils"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func (r *Repository) CreateLedgerEntry(
	ctx context.Context,
	request *dto.CreateLedgerEntry,
) (*models.LedgerEntry, error) {
	if errV := r.ValidateLedgerEntry(request); errV != nil {
		return nil, errV
	}

	ledgerEntryPayload := &models.LedgerEntry{
		ID:                  utils.GenerateUUID(),
		LedgerTransactionID: request.LedgerTransactionID,
		AccountType:         request.AccountType,
		AccountID:           request.AccountID,
		Amount:              request.Amount,
		EntryType:           request.EntryType,
		Currency:            request.Currency,
	}

	if err := r.DB.
		WithContext(ctx).
		Create(&ledgerEntryPayload).
		Error; err != nil {
		return nil, err
	}

	var ledgerEntry *models.LedgerEntry
	if errL := r.DB.
		WithContext(ctx).
		Where("id = ?", ledgerEntryPayload.ID).
		Take(&ledgerEntry).
		Error; errL != nil {
		return nil, errL
	}

	return ledgerEntry, nil
}

func (r *Repository) ValidateLedgerEntry(
	request *dto.CreateLedgerEntry,
) error {
	if request == nil {
		return errors.New("request can't be nil")
	}

	if request.LedgerTransactionID == uuid.Nil {
		return errors.New("ledger_transaction_id is required")
	}

	if request.AccountID == uuid.Nil {
		return errors.New("account_id is required")
	}

	if request.AccountType == "" {
		return errors.New("accont_type is required")
	}

	if request.Amount.LessThanOrEqual(decimal.Zero) {
		return errors.New("amount must be greater than 0")
	}

	if request.Currency == "" {
		return errors.New("currency is required")
	}
	return nil
}

func (r *Repository) CreateLedgerTransaction(
	ctx context.Context,
	request *dto.CreateLedgerTransaction,
) (*models.LedgerTransaction, error) {
	if errV := r.ValidateLedgerTransaction(request); errV != nil {
		return nil, errV
	}

	ledgerTransactionPayload := &models.LedgerTransaction{
		ID:             utils.GenerateUUID(),
		TransactionRef: utils.GenerateLedgerReference(),
		ReferenceID:    request.ReferenceID,
		Type:           request.Type,
		Status:         string(constants.TransferStatusProcessing),
	}

	if errLT := r.DB.
		WithContext(ctx).
		Create(&ledgerTransactionPayload).
		Error; errLT != nil {
		return nil, errLT
	}

	var ledgerTransaction *models.LedgerTransaction
	if errL := r.DB.
		WithContext(ctx).
		Where("id = ?", ledgerTransactionPayload.ID).
		Take(&ledgerTransaction).
		Error; errL != nil {
		return nil, errL
	}

	return ledgerTransaction, nil
}

func (r *Repository) ValidateLedgerTransaction(
	request *dto.CreateLedgerTransaction,
) error {
	if request == nil {
		return errors.New("request can't be nil")
	}

	if request.ReferenceID == "" {
		return errors.New("reference_id is required")
	}

	if request.Type == "" {
		return errors.New("type is required")
	}

	return nil
}

func (r *Repository) UpdateLedgerTransactionStatus(
	ctx context.Context,
	transactionID uuid.UUID,
	status string,
) (*models.LedgerTransaction, error){
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}

	err := r.DB.
		WithContext(ctx).
		Model(&models.LedgerTransaction{}).
		Where("id = ?", transactionID).
		Updates(updates).Error

	if err != nil {
		return nil, err
	}

	var ledgerTransaction *models.LedgerTransaction
	if errT := r.DB.
		WithContext(ctx).
		Where("id = ?", transactionID).
		Take(&ledgerTransaction).
		Error; errT != nil {
		return nil, errT
	}

	return ledgerTransaction, nil
}
