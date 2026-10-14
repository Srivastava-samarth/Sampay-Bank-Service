package services

import (
	"context"
	"errors"
	models "sampay-bank/database/models"
	"sampay-bank/dto"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func (s *Services) CreateBankAccount(
	ctx context.Context,
	bankAccountRequest *dto.CreateBankAccountRequest,
) (*models.BankAccount, error){
	if bankAccountRequest.AccountName == ""{
		return nil, errors.New("account name is required")
	}

	if bankAccountRequest.AccountType == ""{
		return nil, errors.New("account type is required")
	}

	bankAccount, errBA := s.Repo.CreateBankAccount(ctx,bankAccountRequest)
	if errBA != nil{
		return nil, errBA
	}

	return bankAccount, nil
}

func (s *Services) UpdateBankBalance(
	ctx context.Context,
	bankAccountID uuid.UUID,
	balance decimal.Decimal,
) (*models.BankAccount, error){
	if bankAccountID == uuid.Nil{
		return nil, errors.New("bank_account_id is required")
	}

	if balance.LessThanOrEqual(decimal.Zero){
		return nil, errors.New("balance should be greater than 0")
	}

	bankAccount, errBA := s.Repo.UpdateBankBalance(ctx, bankAccountID, balance)
	if errBA != nil{
		return nil, errBA
	}

	return bankAccount, nil
}

func (s *Services) GetBankAccount(
	ctx context.Context,
	bankAccountID uuid.UUID,
) (*models.BankAccount, error){
	if bankAccountID == uuid.Nil{
		return nil, errors.New("bank_account_id is required")
	}

	bankAccount, errBA := s.Repo.GetBankAccountByID(ctx, bankAccountID)
	if errBA != nil{
		return nil, errBA
	}

	return bankAccount, nil
}

func (s *Services) GetBankAccountsByIDs(
	ctx context.Context,
	bankAccountIDs []uuid.UUID,
) ([]models.BankAccount, error){
	if len(bankAccountIDs) == 0{
		return nil, errors.New("bank_account_ids is required")
	}	

	bankAccounts, errBA := s.Repo.GetBankAccountsByIDs(ctx, bankAccountIDs)
	if errBA != nil{
		return nil, errBA
	}

	return bankAccounts, nil
}

func (s *Services) ListBankAccounts(
	ctx context.Context,
) ([]models.BankAccount, error){
	bankAccounts, errBA := s.Repo.ListBankAccounts(ctx)
	if errBA != nil{
		return nil, errBA
	}
	return bankAccounts, nil
}

func (s *Services) UpdateBankAccountStatus(
	ctx context.Context,
	bankAccountID uuid.UUID,
	status string,
) (*models.BankAccount, error){
	if bankAccountID == uuid.Nil{
		return nil, errors.New("bank_account_id is required")
	}

	if status == ""{
		return nil, errors.New("status is required")
	}

	bankAccount, errBA := s.Repo.UpdateBankAccountStatus(ctx, bankAccountID, status)
	if errBA != nil{
		return nil, errBA
	}

	return bankAccount, nil
}

func (s *Services) UpdateBankAccountBalance(
	ctx context.Context,
	bankAccountID uuid.UUID,
	balance decimal.Decimal,
) (*models.BankAccount, error){
	if bankAccountID == uuid.Nil{
		return nil, errors.New("bank_account_id is required")
	}

	if balance == decimal.Zero{
		return nil, errors.New("status is required")
	}

	bankAccount, errBA := s.Repo.UpdateBankAccountBalance(ctx, bankAccountID, balance)
	if errBA != nil{
		return nil, errBA
	}

	return bankAccount, nil
}