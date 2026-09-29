package services

import (
	"context"
	"errors"
	models "sampay-bank/database/models"
	"sampay-bank/dto"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (s *Services) PostTransaction(
	tx *gorm.DB,
	ctx context.Context,
	request *dto.CreateLedgerTransaction,
	entries []*dto.CreateLedgerEntry,
) (*models.LedgerTransaction, error) {

	if request == nil {
		return nil, errors.New("transaction request cannot be nil")
	}

	if request.ReferenceID == "" {
		return nil, errors.New("reference ID is required")
	}
	if len(entries) == 0 {
		return nil, errors.New("no ledger entries were provided")
	}

	for _, entry := range entries {
		if entry == nil {
			return nil, errors.New("ledger entry cannot be nil")
		}
	}

	repo := s.Repo.WithTx(tx)

	ledgerTransaction, err := repo.CreateLedgerTransaction(
		ctx,
		request,
	)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {

		entry.LedgerTransactionID = ledgerTransaction.ID

		_, err = repo.CreateLedgerEntry(ctx, entry)
		if err != nil {
			return nil, err
		}
	}

	return ledgerTransaction, nil
}


func (s *Services) CreateLedgerEntries(
	tx *gorm.DB,
	ctx context.Context,
	entries []*dto.CreateLedgerEntry,
) (int, error) {

	if len(entries) == 0 {
		return 0, errors.New("no entries were provided")
	}

	if tx == nil {
		return 0, errors.New("transaction cannot be nil")
	}

	repo := s.Repo.WithTx(tx)

	for _, entry := range entries {
		if entry == nil {
			return 0, errors.New("ledger entry cannot be nil")
		}

		if entry.LedgerTransactionID == uuid.Nil {
			return 0, errors.New("ledger transaction ID is missing")
		}
	}

	for _, entry := range entries {
		if _, err := repo.CreateLedgerEntry(ctx, entry); err != nil {
			return 0, err
		}
	}

	return len(entries), nil
}