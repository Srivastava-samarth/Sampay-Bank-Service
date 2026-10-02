package activities

import (
	"context"
	"encoding/json"
	"fmt"
	"sampay-bank/constants"
	models "sampay-bank/database/models"
	"sampay-bank/dto"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func (a *Registry) CreateWalletToBankTransfer(
	ctx context.Context,
	request *dto.CreateWalletToBankCreditEvent,
) (*models.Transfer, error) {
	transferRequest := &dto.CreateTrasferRequest{
		EventID:           request.EventID,
		SenderAccountID:   request.Payload.WalletID,
		ReferenceID:       request.Payload.ReferenecID.String(),
		ReceiverAccountID: request.Payload.BankAccountID,
		TransferType:      string(constants.TransferTypeBankTransfer),
		Amount:            request.Payload.Amount,
		Currency:          request.Payload.Currency,
	}

	transfer, errT := a.Services.CreateTrafser(ctx, transferRequest)
	if errT != nil {
		return nil, errT
	}

	return transfer, nil
}

func (a *Registry) ExecuteWalletToBankTransfer(
	ctx context.Context,
	transferID uuid.UUID,
	request *dto.CreateWalletToBankCreditEvent,
	newEvent *models.Event,
) (*dto.CreateWorkflowTransferResult, error) {
	var result *dto.CreateWorkflowTransferResult
	err := a.DB.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			repo := a.Repo.WithTx(tx)
			updatedEvent, errE := repo.UpdateEventStatus(ctx, newEvent.EventID, string(constants.EventStatusProcessing))
			if errE != nil {
				return errE
			}

			transfer, errT := repo.UpdateTransferStatus(ctx, transferID, string(constants.TransferStatusProcessing))
			if errT != nil {
				return errT
			}
			bankAccount, errBA := repo.GetBankAccountByID(ctx, request.Payload.BankAccountID)
			if errBA != nil {
				return errBA
			}

			updatedAmount := bankAccount.Balance.Add(request.Payload.Amount)
			updatedBankAccount, errUBA := repo.UpdateBankBalance(ctx, bankAccount.ID, updatedAmount)
			if errUBA != nil {
				return errUBA
			}

			ledgerTransaction, errLT := a.Services.PostTransaction(
				tx,
				ctx,
				&dto.CreateLedgerTransaction{
					ReferenceID: transfer.ReferenceID,
					Type:        string(constants.TransferTypeBankTransfer),
				},
				[]*dto.CreateLedgerEntry{
					{
						AccountType: string(constants.LedgerAccountWallet),
						AccountID:   request.Payload.WalletID,
						EntryType:   string(constants.LedgerEntryDebit),
						Amount:      request.Payload.Amount,
						Currency:    "INR",
					},
					{
						AccountType: string(constants.LedgerAccountBankAccount),
						AccountID:   updatedBankAccount.ID,
						EntryType:   string(constants.LedgerEntryCredit),
						Amount:      request.Payload.Amount,
						Currency:    "INR",
					},
				},
			)
			if errLT != nil {
				return errLT
			}

			_, errULT := repo.UpdateLedgerTransactionStatus(
				ctx,
				ledgerTransaction.ID,
				string(constants.TransferStatusCompleted),
			)
			if errULT != nil {
				return errULT
			}

			updatedTransfer, errUT := repo.UpdateTransferStatus(
				ctx,
				transfer.ID,
				string(constants.TransferStatusCompleted),
			)
			if errUT != nil {
				return errUT
			}

			// Mark event as processed.
			updatedNewEvent, err := repo.UpdateEventStatus(
				ctx,
				newEvent.EventID,
				string(constants.EventStatusProcessed),
			)
			if err != nil {
				return fmt.Errorf(
					"mark event processed: %w",
					err,
				)
			}

			payload, err := json.Marshal(updatedTransfer)
			if err != nil {
				return fmt.Errorf("marshal response payload: %w", err)
			}

			jsonPayload := datatypes.JSON(payload)

			outboundEventPayload := &dto.CreateEventRequest{
				EventID:   updatedNewEvent.EventID,
				EventType: string(constants.EventTypeWalletToBankTransferCompleted),
				Direction: string(constants.EventDirectionOutbound),
				Status:    string(constants.EventStatusPending),
				Payload:   jsonPayload,
			}

			outboundEvent, errCE := repo.CreateEvent(ctx, outboundEventPayload)
			if errCE != nil {
				return fmt.Errorf("create outbound event: %w", errCE)
			}

			result = &dto.CreateWorkflowTransferResult{
				Transfer:      updatedTransfer,
				OutboundEvent: outboundEvent,
				EventID:       updatedEvent.ID,
			}
			return nil
		},
	)

	if err != nil {
		return nil, err
	}

	return result, nil
}
