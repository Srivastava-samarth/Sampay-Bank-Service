package activities

import (
	"context"
	"encoding/json"
	"fmt"
	"sampay-bank/constants"
	models "sampay-bank/database/models"
	"sampay-bank/dto"
	"sampay-bank/utils"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func (a *Registry) CreateBankToWalletTransfer(
	ctx context.Context,
	request *dto.CreateBankToWalletDebitEvent,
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

func (a *Registry) ExecuteBankToWalletTransfer(
	ctx context.Context,
	transferID uuid.UUID,
	request *dto.CreateBankToWalletDebitEvent,
	newEvent *models.Event,
) (*dto.CreateWorkflowTransferResult, error) {
	var result *dto.CreateWorkflowTransferResult
	fees, errF := utils.CalculateFees(request.Payload.Amount)
	if errF != nil {
		return nil, errF
	}
	totalAmount := request.Payload.Amount.Add(fees)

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

			sampayBankAccountID, errSMBA := uuid.Parse(a.Config.SampayBankAccountID)
			if errSMBA != nil {
				return errSMBA
			}
			sampayBankAccount, errSMBA := repo.GetBankAccountByID(ctx, sampayBankAccountID)
			if errSMBA != nil {
				return errSMBA
			}


			if bankAccount.Balance.LessThan(totalAmount.Add(decimal.NewFromInt(1000))) {
				return fmt.Errorf("insufficient balance in bank account")
			}

			updatedAmount := bankAccount.Balance.Sub(totalAmount)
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
						AccountType: string(constants.LedgerAccountBankAccount),
						AccountID:   updatedBankAccount.ID,
						EntryType:   string(constants.LedgerEntryDebit),
						Amount:      totalAmount,
						Currency:    "INR",
					},
					{
						AccountType: string(constants.LedgerAccountWallet),
						AccountID:   request.Payload.WalletID,
						EntryType:   string(constants.LedgerEntryCredit),
						Amount:      totalAmount,
						Currency:    "INR",
					},
				},
			)
			if errLT != nil {
				return errLT
			}

			updatedSampayBankBalance := sampayBankAccount.Balance.Add(fees)
			updatedSampayBankAccount, errUSMBA := repo.UpdateBankBalance(ctx, sampayBankAccount.ID, updatedSampayBankBalance)
			if errUSMBA != nil {
				return errUSMBA
			}

			_, errLE := a.Services.CreateLedgerEntries(
				tx,
				ctx,
				[]*dto.CreateLedgerEntry{
					{
						LedgerTransactionID: ledgerTransaction.ID,
						AccountType:         string(constants.LedgerAccountWallet),
						AccountID:           request.Payload.WalletID,
						EntryType:           string(constants.LedgerEntryDebit),
						Amount:              fees,
						Currency:            "INR",
					},
					{
						LedgerTransactionID: ledgerTransaction.ID,
						AccountType:         string(constants.LedgerAccountBankAccount),
						AccountID:           updatedSampayBankAccount.ID,
						EntryType:           string(constants.LedgerEntryCredit),
						Amount:              fees,
						Currency:            "INR",
					},
				},
			)
			if errLE != nil {
				return fmt.Errorf(
					"create fee ledger entries: %w",
					errLE,
				)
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
				EventType: string(constants.EventTypeBankToWalletTransferCompleted),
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
