package services

import (
	"context"
	"errors"
	models "sampay-bank/database/models"
	"sampay-bank/dto"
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