package services

import (
	"context"
	"errors"
	models "sampay-bank/database/models"
	"sampay-bank/dto"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func (s *Services) CreateTrafser(
	ctx context.Context,
	request *dto.CreateTrasferRequest,
) (*models.Transfer, error) {
	if errV := s.ValidateTransferPayload(request); errV != nil {
		return nil, errV
	}

	transfer, errT := s.Repo.CreateTransfer(ctx, request)
	if errT != nil {
		return nil, errT
	}

	return transfer, nil
}

func (s *Services) ValidateTransferPayload(
	request *dto.CreateTrasferRequest,
) error {
	if request == nil {
		return errors.New("request can't be null")
	}

	if request.EventID == uuid.Nil {
		return errors.New("event_id is required")
	}

	if request.SenderAccountID == uuid.Nil {
		return errors.New("sender_account_id is required")
	}

	if request.ReceiverAccountID == uuid.Nil {
		return errors.New("receiver_account_id is required")
	}

	if request.Amount.LessThanOrEqual(decimal.Zero) {
		return errors.New("amouht should be grater than 0")
	}

	if request.Currency == "" {
		return errors.New("currency is required")
	}

	if request.TransferType == "" {
		return errors.New("trasfer_type is required")
	}

	return nil

}

func (s *Services) UpdateTransferStatus(
	ctx context.Context,
	ID uuid.UUID,
	status string,
) (*models.Transfer, error){
	if ID == uuid.Nil{
		return nil, errors.New("id is required")
	}

	if status == ""{
		return nil, errors.New("status is required")
	}

	transfer, errT := s.Repo.UpdateTransferStatus(ctx, ID, status)
	if errT != nil{
		return nil, errT
	}

	return transfer, nil
}
