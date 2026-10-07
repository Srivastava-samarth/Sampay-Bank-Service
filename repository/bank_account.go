package repository

import (
	"context"
	"sampay-bank/constants"
	models "sampay-bank/database/models"
	"sampay-bank/dto"
	"sampay-bank/utils"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm/clause"
)

func (r *Repository) CreateBankAccount(
	ctx context.Context,
	bankAccountRequest *dto.CreateBankAccountRequest,
) (*models.BankAccount, error) {
	newBankAccount := &models.BankAccount{
		ID:            utils.GenerateUUID(),
		AccountNumber: utils.GenerateBankAccountNumber(),
		AccountName:   bankAccountRequest.AccountName,
		BankName:      constants.BankName,
		IFSCCode:      constants.IFSCCode,
		AccountType:   bankAccountRequest.AccountType,
		Balance:       decimal.NewFromInt(10000),
		Status:        constants.BankAccountStatusActive,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	if err := r.DB.WithContext(ctx).Create(newBankAccount).Error; err != nil {
		return nil, err
	}
	return newBankAccount, nil
}

func (r *Repository) GetBankAccountByID(
	ctx context.Context,
	id uuid.UUID,
) (*models.BankAccount, error) {
	var account models.BankAccount

	err := r.DB.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&account, "id = ?", id).Error
	if err != nil {
		return nil, err
	}

	return &account, nil
}

func (r *Repository) ListBankAccounts(
	ctx context.Context,
) ([]models.BankAccount, error) {
	var accounts []models.BankAccount

	err := r.DB.WithContext(ctx).
		Order("created_at DESC").
		Find(&accounts).Error
	if err != nil {
		return nil, err
	}

	return accounts, nil
}

func (r *Repository) UpdateBankBalance(
	ctx context.Context,
	bankAccountID uuid.UUID,
	balance decimal.Decimal,
) (*models.BankAccount, error){
	updates := map[string]interface{}{
		"balance":     balance,
		"updated_at": time.Now(),
	}

	err := r.DB.
		WithContext(ctx).
		Model(&models.BankAccount{}).
		Where("id = ?", bankAccountID).
		Updates(updates).Error

	if err != nil {
		return nil, err
	}

	var bankAccount *models.BankAccount
	if errT := r.DB.
		WithContext(ctx).
		Where("id = ?", bankAccountID).
		Take(&bankAccount).
		Error; errT != nil {
		return nil, errT
	}

	return bankAccount, nil
}

func (r *Repository) GetBankAccountsByIDs(
	ctx context.Context,
	ids []uuid.UUID,
) ([]models.BankAccount, error){
	var accounts []models.BankAccount
	err := r.DB.WithContext(ctx).
		Where("id IN ?", ids).
		Find(&accounts).Error
	if err != nil {
		return nil, err
	}

	return accounts, nil
}
