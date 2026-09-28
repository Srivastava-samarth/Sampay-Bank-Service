package activities

import (
	"context"
	"encoding/json"
	"fmt"
	"sampay-bank/constants"
	"sampay-bank/dto"

	"github.com/google/uuid"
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
			_, err := repo.UpdateEventStatus(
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
			_, err = repo.UpdateEventStatus(
				ctx,
				request.EventID,
				string(constants.EventStatusProcessed),
			)
			if err != nil {
				return fmt.Errorf(
					"mark event processed: %w",
					err,
				)
			}

			result = dto.CreateBankAccountResult{
				BankAccountID: bankAccount.ID,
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
	result dto.CreateBankAccountResult,
	requestEventID uuid.UUID,
) error {
	event := dto.BankAccountCreatedEvent{
		EventID:        uuid.New(),
		RequestEventID: requestEventID,
		AccountID:      result.BankAccountID,
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf(
			"marshal bank account created event: %w",
			err,
		)
	}

	if err := r.Publisher.Publish(
		ctx,
		"bank.sampay.account.created",
		payload,
	); err != nil {
		return fmt.Errorf(
			"publish bank account created event: %w",
			err,
		)
	}

	return nil
}
