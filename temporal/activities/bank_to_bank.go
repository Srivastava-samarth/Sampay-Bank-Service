package activities

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sampay-bank/constants"
	models "sampay-bank/database/models"
	"sampay-bank/dto"
	"sampay-bank/security"
	"sampay-bank/utils"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func (a *Registry) CreateTransfer(
	ctx context.Context,
	request *dto.CreateBankToBankTransferEvent,
) (*models.Transfer, error) {
	transferRequest := &dto.CreateTrasferRequest{
		EventID:           request.EventID,
		SenderAccountID:   request.Payload.SenderAccountID,
		ReferenceID:       request.Payload.ReferenecID.String(),
		ReceiverAccountID: request.Payload.ReceiverAccountID,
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

func (a *Registry) UpdateTransferStatus(
	ctx context.Context,
	transferID uuid.UUID,
	status string,
) (*models.Transfer, error) {
	return a.Services.UpdateTransferStatus(ctx, transferID, status)
}

func (a *Registry) ExecuteBankToBankTransfer(
	ctx context.Context,
	transferID uuid.UUID,
	request *dto.CreateBankToBankTransferEvent,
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
			event, errE := repo.UpdateEventStatus(ctx, request.EventID, string(constants.EventStatusProcessing))
			if errE != nil {
				return errE
			}

			transfer, errT := repo.UpdateTransferStatus(ctx, transferID, string(constants.TransferStatusProcessing))
			if errT != nil {
				return errT
			}

			senderBankAccount, errSBA := repo.GetBankAccountByID(ctx, request.Payload.SenderAccountID)
			if errSBA != nil {
				return errSBA
			}

			receiverBankAccount, errRBA := repo.GetBankAccountByID(ctx, request.Payload.ReceiverAccountID)
			if errRBA != nil {
				return errRBA
			}

			sampayBankAccountID, errSMBA := uuid.Parse(a.Config.SampayBankAccountID)
			if errSMBA != nil {
				return errSMBA
			}
			sampayBankAccount, errSMBA := repo.GetBankAccountByID(ctx, sampayBankAccountID)
			if errSMBA != nil {
				return errSMBA
			}

			if senderBankAccount.Balance.LessThan(totalAmount.Add(decimal.NewFromInt(1000))) {
				return errors.New("insufficient balance")
			}

			updatedSenderBankBalance := senderBankAccount.Balance.Sub(totalAmount)
			updatedSenderBankAccount, errUSBA := repo.UpdateBankBalance(ctx, senderBankAccount.ID, updatedSenderBankBalance)
			if errUSBA != nil {
				return errUSBA
			}

			updatedReceiverBankBalance := receiverBankAccount.Balance.Add(request.Payload.Amount)
			updatedReceiverBankAccount, errURBA := repo.UpdateBankBalance(ctx, receiverBankAccount.ID, updatedReceiverBankBalance)
			if errURBA != nil {
				return errURBA
			}

			updatedSampayBankBalance := sampayBankAccount.Balance.Add(fees)
			updatedSampayBankAccount, errUSMBA := repo.UpdateBankBalance(ctx, sampayBankAccount.ID, updatedSampayBankBalance)
			if errUSMBA != nil {
				return errUSMBA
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
						AccountID:   updatedSenderBankAccount.ID,
						EntryType:   string(constants.LedgerEntryDebit),
						Amount:      request.Payload.Amount,
						Currency:    "INR",
					},
					{
						AccountType: string(constants.LedgerAccountBankAccount),
						AccountID:   updatedReceiverBankAccount.ID,
						EntryType:   string(constants.LedgerEntryCredit),
						Amount:      request.Payload.Amount,
						Currency:    "INR",
					},
				},
			)

			if errLT != nil {
				return errLT
			}

			_, errLE := a.Services.CreateLedgerEntries(
				tx,
				ctx,
				[]*dto.CreateLedgerEntry{
					{
						LedgerTransactionID: ledgerTransaction.ID,
						AccountType:         string(constants.LedgerAccountBankAccount),
						AccountID:           updatedSenderBankAccount.ID,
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
				transferID,
				string(constants.TransferStatusCompleted),
			)
			if errUT != nil {
				return errUT
			}

			// Mark event as processed.
			updatedEvent, err := repo.UpdateEventStatus(
				ctx,
				event.EventID,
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
				EventID:   updatedEvent.ID,
				EventType: string(constants.EventTypeBankTransferCompleted),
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

func (r *Registry) PublishBankTransferCompleted(
	ctx context.Context,
	outgoingEventPayload *dto.TransferWorkflowEventResponsePayload,
	subject constants.EventType,
) error {

	event, errE := r.Repo.GetEventByEventID(ctx, outgoingEventPayload.EventID)
	if errE != nil {
		return errE
	}

	if event == nil {
		return fmt.Errorf("outbound event not found: %s", outgoingEventPayload.EventID)
	}

	jsonPayload, err := json.Marshal(outgoingEventPayload)
	if err != nil {
		return fmt.Errorf("marshal outbound event payload: %w", err)
	}

	if err := r.Publisher.Publish(
		ctx,
		subject,
		security.EventEnvelope{
			EventID:   event.EventID,
			EventType: string(subject),
			Payload:   json.RawMessage(jsonPayload),
		},
	); err != nil {
		return fmt.Errorf("publish bank transfer event: %w", err)
	}

	if _, err := r.Services.UpdateEventStatus(
		ctx,
		event.EventID,
		string(constants.EventStatusProcessed),
	); err != nil {
		return fmt.Errorf("mark outbound event completed: %w", err)
	}

	return nil
}

func (r *Registry) PublishBankTransferFailed(
	ctx context.Context,
	outgoingFailedEventPayload *dto.TransferWorkflowEventFailedResponsePayload,
	subject constants.EventType,
) error {

	event, errE := r.Repo.GetEventByEventID(ctx, outgoingFailedEventPayload.RequestedEventID)
	if errE != nil {
		return errE
	}

	if event == nil {
		return fmt.Errorf("event not found: %s", outgoingFailedEventPayload.RequestedEventID)
	}

	jsonPayload, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("marshal response payload: %w", err)
	}

	if err := r.Publisher.Publish(
		ctx,
		subject,
		security.EventEnvelope{
			EventID:   event.EventID,
			EventType: string(subject),
			Payload:   json.RawMessage(jsonPayload),
		},
	); err != nil {
		return fmt.Errorf("publish bank transfer failed event: %w", err)
	}

	if _, err := r.Services.UpdateEventStatus(
		ctx,
		event.EventID,
		string(constants.EventStatusFailed),		
	); err != nil {
		return fmt.Errorf("mark event completed: %w", err)
	}

	return nil
}
