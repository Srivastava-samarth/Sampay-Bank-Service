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

func (a *Registry) CreateBankToVaultTransfer(
	ctx context.Context,
	request *dto.CreateVaultTopupEvent,
) (*models.Transfer, error) {

	sampayBankAccountID, errSMBA := uuid.Parse(a.Config.SampayBankAccountID)
	if errSMBA != nil {
		return nil, errSMBA
	}
	sampayBankAccount, errSMBA := a.Repo.GetBankAccountByID(ctx, sampayBankAccountID)
	if errSMBA != nil {
		return nil, errSMBA
	}

	transferRequest := &dto.CreateTrasferRequest{
		EventID:           request.EventID,
		SenderAccountID:   sampayBankAccount.ID,
		ReferenceID:       request.Payload.ReferenecID.String(),
		ReceiverAccountID: request.Payload.VaultID,
		TransferType:      string(constants.TransferTypeVaultTopup),
		Amount:            request.Payload.Amount,
		Currency:          request.Payload.Currency,
	}

	transfer, errT := a.Services.CreateTrafser(ctx, transferRequest)
	if errT != nil {
		return nil, errT
	}

	return transfer, nil
}

func (a *Registry) ExecuteBankToVaultTransfer(
	ctx context.Context,
	transferID uuid.UUID,
	request *dto.CreateVaultTopupEvent,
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

			sampayBankAccountID, errSMBA := uuid.Parse(a.Config.SampayBankAccountID)
			if errSMBA != nil {
				return errSMBA
			}
			sampayBankAccount, errSMBA := repo.GetBankAccountByID(ctx, sampayBankAccountID)
			if errSMBA != nil {
				return errSMBA
			}

			if sampayBankAccount.Balance.LessThan(request.Payload.Amount) {
				return fmt.Errorf("insufficient balance in Sampay bank account")
			}

			updatedSampayBankAccount, errUSB := repo.UpdateBankBalance(ctx, sampayBankAccount.ID, sampayBankAccount.Balance.Sub(request.Payload.Amount))
			if errUSB != nil {
				return errUSB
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
						AccountType: string(constants.LedgerAccountBankAccount),
						AccountID:   updatedSampayBankAccount.ID,
						EntryType:   string(constants.LedgerEntryDebit),
						Amount:      request.Payload.Amount,
						Currency:    "INR",
					},
					{
						AccountType: string(constants.LedgerAccountVault),
						AccountID:   request.Payload.VaultID,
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
				EventType: string(constants.EventTypeVaultTopupCompleted),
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
