package repository

import (
	"context"
	"sampay-bank/constants"
	models "sampay-bank/database/models"
	"sampay-bank/dto"
	"sampay-bank/utils"
	"time"

	"github.com/google/uuid"
)

func (r *Repository) CreateTransfer(
	ctx context.Context,
	request *dto.CreateTrasferRequest,
) (*models.Transfer, error) {
	transferRequest := &models.Transfer{
		ID:                utils.GenerateUUID(),
		EventID:           request.EventID,
		SenderAccountID:   request.SenderAccountID,
		ReceiverAccountID: request.ReceiverAccountID,
		Amount:            request.Amount,
		TransferType:      request.TransferType,
		ReferenceID:       request.ReferenceID,
		Status:            string(constants.TransferStatusPending),
	}

	if err := r.DB.WithContext(ctx).
		Create(&transferRequest).
		Error; err != nil {
		return nil, err
	}

	var transfer *models.Transfer
	if errT := r.DB.WithContext(ctx).
		Where("id = ?", transferRequest.ID).
		Take(&transfer).
		Error; errT != nil {
		return nil, errT
	}

	return transfer, nil
}

func (r *Repository) UpdateTransferStatus(
	ctx context.Context,
	ID uuid.UUID,
	status string,
) (*models.Transfer, error) {
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}

	err := r.DB.
		WithContext(ctx).
		Model(&models.Transfer{}).
		Where("id = ?", ID).
		Updates(updates).Error

	if err != nil {
		return nil, err
	}

	var trasnfer *models.Transfer
	if errT := r.DB.
		WithContext(ctx).
		Where("id = ?", ID).
		Take(&trasnfer).
		Error; errT != nil {
		return nil, errT
	}

	return trasnfer, nil
}
