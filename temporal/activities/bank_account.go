package activities

import (
	"context"
	"encoding/json"
	"fmt"

	"sampay-bank/constants"
	"sampay-bank/dto"
	"sampay-bank/security"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func (r *Registry) CreateBankAccount(
	ctx context.Context,
	request *dto.CreateBankAccountEvent,
) (*dto.CreateBankAccountResult, error) {

	var result dto.CreateBankAccountResult

	err := r.DB.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			repo := r.Repo.WithTx(tx)

			// Mark event as processing.
			event, err := repo.UpdateEventStatus(
				ctx,
				request.EventID,
				string(constants.EventStatusProcessing),
			)
			if err != nil {
				return fmt.Errorf(
					"mark event processing: %w",
					err,
				)
			}

			bankAccountPayload := &dto.CreateBankAccountRequest{
				AccountName: request.Payload.AccountName,
				AccountType: request.Payload.AccountType,
			}

			bankAccount, err := repo.CreateBankAccount(
				ctx,
				bankAccountPayload,
			)
			if err != nil {
				return fmt.Errorf(
					"create bank account: %w",
					err,
				)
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

			payload, err := json.Marshal(bankAccount)
			if err != nil {
				return fmt.Errorf("marshal response payload: %w", err)
			}

			jsonPayload := datatypes.JSON(payload)

			outboundEventPayload := &dto.CreateEventRequest{
				EventID:   updatedEvent.ID,
				EventType: "bank.sampay.account.created",
				Direction: string(constants.EventDirectionOutbound),
				Status:    string(constants.EventStatusPending),
				Payload:   jsonPayload,
			}

			outboundEvent, errCE := repo.CreateEvent(ctx, outboundEventPayload)
			if errCE != nil {
				return fmt.Errorf("create outbound event: %w", errCE)
			}

			result = dto.CreateBankAccountResult{
				BankAccountID: bankAccount.ID,
				OutboundEvent: outboundEvent,
				EventID:       request.EventID,
			}

			return nil
		},
	)

	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *Registry) MarkEventFailed(
	ctx context.Context,
	eventID uuid.UUID,
) error {
	_, err := r.Services.UpdateEventStatus(
		ctx,
		eventID,
		string(constants.EventStatusFailed),
	)
	if err != nil {
		return fmt.Errorf(
			"mark event failed: %w",
			err,
		)
	}

	return nil
}

func (r *Registry) PublishBankAccountCreated(
	ctx context.Context,
	outgoingPayload *dto.BankAccountEventResponsePayload,
) error {

	event, errE := r.Repo.GetEventByEventID(ctx, outgoingPayload.EventID)
	if errE != nil {
		return errE
	}

	if event == nil {
		return fmt.Errorf("outbound event not found: %s", outgoingPayload.EventID)
	}

	payload, err := json.Marshal(outgoingPayload)
	if err != nil {
		return fmt.Errorf("marshal response payload: %w", err)
	}

	jsonPayload := datatypes.JSON(payload)

	if err := r.Publisher.Publish(
		ctx,
		constants.EventTypeBankAccountCreated,
		security.EventEnvelope{
			EventID:   event.EventID,
			EventType: string(constants.EventTypeBankAccountCreated),
			Payload:   json.RawMessage(jsonPayload),
		},
	); err != nil {
		return fmt.Errorf("publish bank account event: %w", err)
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

func (r *Registry) PublishBankAccountFailed(
	ctx context.Context,
	outgoingFailed *dto.BankAccountEventFailedResponsePayload,
) error {

	event, errE := r.Repo.GetEventByEventID(ctx, outgoingFailed.RequestedEventID)
	if errE != nil {
		return errE
	}

	if event == nil {
		return fmt.Errorf("event not found: %s", outgoingFailed.RequestedEventID)
	}

	payload, err := json.Marshal(outgoingFailed)
	if err != nil {
		return fmt.Errorf("marshal response payload: %w", err)
	}

	jsonPayload := datatypes.JSON(payload)

	if err := r.Publisher.Publish(
		ctx,
		constants.EventTypeBankAccountCreateFailed,
		security.EventEnvelope{
			EventID:   event.EventID,
			EventType: string(constants.EventTypeBankAccountCreateFailed),
			Payload:   json.RawMessage(jsonPayload),
		},
	); err != nil {
		return fmt.Errorf("publish bank account event: %w", err)
	}

	if _, err := r.Services.UpdateEventStatus(
		ctx,
		event.EventID,
		string(constants.EventStatusProcessed),
	); err != nil {
		return fmt.Errorf("mark event completed: %w", err)
	}

	return nil
}
