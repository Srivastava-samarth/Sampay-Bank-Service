package activities

import (
	"context"
	"sampay-bank/constants"
	models "sampay-bank/database/models"
	"sampay-bank/dto"

	"github.com/google/uuid"
)

func (a *Registry) CreateWalletToBankTransfer(
	ctx context.Context,
	request *dto.CreateBankCreditEvent,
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

func (a *Registry) ExecuteWalletToBank(
	ctx context.Context,
	transferID uuid.UUID,
	request *dto.CreateWalletToBankRequest,
	newEvent *models.Event,
) (*dto.WalletToBankResponse, error){
	var result *dto.WalletToBankResponse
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
			bankAccount, errBA := repo.GetBankAccountByID(ctx, request.BankAccountID)
			if errBA != nil{
				return errBA
			}

			updatedAmount := bankAccount.Balance.Add(request.Amount)
			updatedBankAccount, errUBA := repo.UpdateBankBalance(ctx, bankAccount.ID, updatedAmount)
			if errUBA != nil{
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
						AccountType: string(constants.LedgerAcoountWallet),
						AccountID:   request.WalletID,
						EntryType:   string(constants.LedgerEntryDebit),
						Amount:      request.Amount,
						Currency:    "INR",
					},
					{
						AccountType: string(constants.LedgerAccountBankAccount),
						AccountID:   updatedBankAccount.ID,
						EntryType:   string(constants.LedgerEntryCredit),
						Amount:      request.Amount,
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

			responsePayload := &dto.TransferCompletedEvent{
				EventID:        utils.GenerateUUID(),
				TransferID:     updatedTransfer.ID,
				RequestEventID: updatedEvent.ID,
			}

			payload, err := json.Marshal(responsePayload)
			if err != nil {
				return fmt.Errorf("marshal response payload: %w", err)
			}

			jsonPayload := datatypes.JSON(payload)

			outboundEvent := &dto.CreateEventRequest{
				EventID:   responsePayload.EventID,
				EventType: "bank.sampay.trasfer.completed",
				Direction: string(constants.EventDirectionOutbound),
				Status:    string(constants.EventStatusPending),
				Payload:   jsonPayload,
			}

			_, errCE := repo.CreateEvent(ctx, outboundEvent)
			if errCE != nil {
				return fmt.Errorf("create outbound event: %w", errCE)
			}

			result = &dto.WalletToBankResponse{
				TransferID: updatedTransfer.ID,
				ReferenecID: transfer.ReferenceID,
				RequestedEventID: event.ID,
				BankAccountID: updatedBankAccount.ID,
				Amount: request.Amount,
				Currency: request.Currency,
				OutboundEventID: ,
			}



			return nil
		},
	)

	if err != nil{
		return nil, err
	}

	return result, nil
}