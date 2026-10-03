package nats

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sampay-bank/constants"
	models "sampay-bank/database/models"
	"sampay-bank/dto"
	"sampay-bank/temporal"
	"sampay-bank/temporal/workflows"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"
	"go.temporal.io/sdk/client"
	"gorm.io/datatypes"
)

const CreateBankAccountSubject = "bank.account.create.requested"

func (c *Client) handleCreateBankAccount(
	msg jetstream.Msg,
) error {
	// decode request
	var request *dto.CreateBankAccountEvent

	if err := json.Unmarshal(msg.Data(), &request); err != nil {
		return fmt.Errorf("unmarshal bank account request: %w", err)
	}

	// validate request
	if request.EventID == uuid.Nil {
		return errors.New("event_id is required")
	}

	if request.EventType == "" {
		return errors.New("event_type is required")
	}

	if request.Payload == nil {
		return errors.New("payload can't be empty")
	}

	if request.Payload.AccountName == "" {
		return errors.New("account_name is required")
	}

	if request.Payload.AccountType == "" {
		return errors.New("account_type is required")
	}

	// idempotency check
	existingEvent, err := c.service.GetEventByEventID(
    context.Background(),
    request.EventID,
)
if err != nil {
    return err
}

var event *models.Event

if existingEvent != nil {
    switch existingEvent.Status {
    case string(constants.EventStatusProcessing),
        string(constants.EventStatusProcessed),
        string(constants.EventStatusFailed):
        return nil

    case string(constants.EventStatusPending):
        event = existingEvent

    default:
        return fmt.Errorf(
            "unknown event status: %s",
            existingEvent.Status,
        )
    }
}

if existingEvent == nil {
    eventPayload := &dto.CreateEventRequest{
        EventID:   request.EventID,
        EventType: request.EventType,
        Status:    string(constants.EventStatusPending),
        Direction: string(constants.EventDirectionInbound),
        Payload:   datatypes.JSON(msg.Data()),
    }

    event, err = c.service.CreateEvent(
        context.Background(),
        eventPayload,
    )
    if err != nil {
        return err
    }
}

workflowOptions := client.StartWorkflowOptions{
    ID:        "bank-account-creation-" + event.EventID.String(),
    TaskQueue: temporal.BankAccountCreationTaskQueue,
}

_, err = c.temporalClient.ExecuteWorkflow(
    context.Background(),
    workflowOptions,
    workflows.CreateBankAccountFlow,
    request,
)
if err != nil {
    return err
}

return nil
}

func (c *Client) handleBankToBankTransfer(
	msg jetstream.Msg,
) error {
	var request *dto.CreateBankToBankTransferEvent
	if err := json.Unmarshal(msg.Data(), &request); err != nil {
		return fmt.Errorf("unmarshal bank account request: %w", err)
	}

	// validate request
	if request.EventID == uuid.Nil {
		return errors.New("event_id is required")
	}

	if request.EventType == "" {
		return errors.New("event_type is required")
	}

	if request.Payload == nil {
		return errors.New("payload can't be empty")
	}

	// idempotency check
	existingEvent, errEE := c.service.GetEventByEventID(context.Background(), request.EventID)
	if errEE != nil {
		return errEE
	}

	if existingEvent != nil {
		switch existingEvent.Status {
		case string(constants.EventStatusPending):
			return nil

		case string(constants.EventStatusProcessing):
			return nil

		case string(constants.EventStatusProcessed):
			return nil

		case string(constants.EventStatusFailed):
			return nil

		default:
			return fmt.Errorf(
				"unknown event status: %s",
				existingEvent.Status,
			)
		}
	}

	eventPayload := &dto.CreateEventRequest{
		EventID:   request.EventID,
		EventType: request.EventType,
		Status:    string(constants.EventStatusPending),
		Direction: string(constants.EventDirectionInbound),
		Payload:   datatypes.JSON(msg.Data()),
	}

	event, errE := c.service.CreateEvent(context.Background(), eventPayload)
	if errE != nil {
		return errE
	}

	workflowOptions := client.StartWorkflowOptions{
		ID:        "bank-to-bank-transfer-" + event.EventID.String(),
		TaskQueue: temporal.BankToBankTransferTaskQueue,
	}

	_, errW := c.temporalClient.ExecuteWorkflow(
		context.Background(),
		workflowOptions,
		workflows.BankToBankTransfer,
		request,
		event,
	)

	if errW != nil {
		return errW
	}

	return nil
}

func (c *Client) handleBankCredit(
	msg jetstream.Msg,
) error {
	var request *dto.CreateWalletToBankCreditEvent
	if err := json.Unmarshal(msg.Data(), &request); err != nil {
		return fmt.Errorf("unmarshal bank credit request: %w", err)
	}

	// validate request
	if request.EventID == uuid.Nil {
		return errors.New("event_id is required")
	}

	if request.EventType == "" {
		return errors.New("event_type is required")
	}

	if request.Payload == nil {
		return errors.New("payload can't be empty")
	}

	// idempotency check
	existingEvent, errEE := c.service.GetEventByEventID(context.Background(), request.EventID)
	if errEE != nil {
		return errEE
	}

	if existingEvent != nil {
		switch existingEvent.Status {
		case string(constants.EventStatusPending):
			return nil

		case string(constants.EventStatusProcessing):
			return nil

		case string(constants.EventStatusProcessed):
			return nil

		case string(constants.EventStatusFailed):
			return nil

		default:
			return fmt.Errorf(
				"unknown event status: %s",
				existingEvent.Status,
			)
		}
	}

	eventPayload := &dto.CreateEventRequest{
		EventID:   request.EventID,
		EventType: request.EventType,
		Status:    string(constants.EventStatusPending),
		Direction: string(constants.EventDirectionInbound),
		Payload:   datatypes.JSON(msg.Data()),
	}

	event, errE := c.service.CreateEvent(context.Background(), eventPayload)
	if errE != nil {
		return errE
	}

	workflowOptions := client.StartWorkflowOptions{
		ID:        "wallet-to-bank-transfer-" + event.EventID.String(),
		TaskQueue: temporal.WalletToBankTransferTaskQueue,
	}

	_, errW := c.temporalClient.ExecuteWorkflow(
		context.Background(),
		workflowOptions,
		workflows.WalletToBankTransfer,
		request,
		event,
	)

	if errW != nil {
		return errW
	}

	return nil

}

func (c *Client) handleBankDebit(
	msg jetstream.Msg,
) error{
	var request *dto.CreateBankToWalletDebitEvent
	if err := json.Unmarshal(msg.Data(), &request); err != nil {
		return fmt.Errorf("unmarshal bank debit request: %w", err)
	}

	// validate request
	if request.EventID == uuid.Nil {
		return errors.New("event_id is required")
	}

	if request.EventType == "" {
		return errors.New("event_type is required")
	}

	if request.Payload == nil {
		return errors.New("payload can't be empty")
	}

	// idempotency check
	existingEvent, errEE := c.service.GetEventByEventID(context.Background(), request.EventID)
	if errEE != nil {
		return errEE
	}

	if existingEvent != nil {
		switch existingEvent.Status {
		case string(constants.EventStatusPending):
			return nil

		case string(constants.EventStatusProcessing):
			return nil

		case string(constants.EventStatusProcessed):
			return nil

		case string(constants.EventStatusFailed):
			return nil

		default:
			return fmt.Errorf(
				"unknown event status: %s",
				existingEvent.Status,
			)
		}
	}

	eventPayload := &dto.CreateEventRequest{
		EventID:   request.EventID,
		EventType: request.EventType,
		Status:    string(constants.EventStatusPending),
		Direction: string(constants.EventDirectionInbound),
		Payload:   datatypes.JSON(msg.Data()),
	}

	event, errE := c.service.CreateEvent(context.Background(), eventPayload)
	if errE != nil {
		return errE
	}

	workflowOptions := client.StartWorkflowOptions{
		ID:        "bank-to-wallet-transfer-" + event.EventID.String(),
		TaskQueue: temporal.BankToWalletTransferTaskQueue,
	}

	_, errW := c.temporalClient.ExecuteWorkflow(
		context.Background(),
		workflowOptions,
		workflows.BankToWalletTransfer,
		request,
		event,
	)

	if errW != nil {
		return errW
	}

	return nil
}

func (c *Client) handleVaultTopup(
	msg jetstream.Msg,
) error {
	var request *dto.CreateVaultTopupEvent	

	if err := json.Unmarshal(msg.Data(), &request); err != nil {
		return fmt.Errorf("unmarshal vault topup request: %w", err)
	}

	if request.EventID == uuid.Nil {
		return errors.New("event_id is required")
	}

	if request.EventType == "" {
		return errors.New("event_type is required")
	}

	if request.Payload == nil {
		return errors.New("payload can't be empty")
	}

	// idempotency check
	existingEvent, errEE := c.service.GetEventByEventID(context.Background(), request.EventID)
	if errEE != nil {
		return errEE
	}

	if existingEvent != nil {
		switch existingEvent.Status {
		case string(constants.EventStatusPending):
			return nil

		case string(constants.EventStatusProcessing):
			return nil

		case string(constants.EventStatusProcessed):
			return nil

		case string(constants.EventStatusFailed):
			return nil

		default:
			return fmt.Errorf(
				"unknown event status: %s",
				existingEvent.Status,
			)
		}
	}

	eventPayload := &dto.CreateEventRequest{
		EventID:   request.EventID,
		EventType: request.EventType,
		Status:    string(constants.EventStatusPending),
		Direction: string(constants.EventDirectionInbound),
		Payload:   datatypes.JSON(msg.Data()),
	}

	event, errE := c.service.CreateEvent(context.Background(), eventPayload)
	if errE != nil {
		return errE
	}

	workflowOptions := client.StartWorkflowOptions{
		ID:        "bank-to-vault-transfer-" + event.EventID.String(),
		TaskQueue: temporal.BankToVaultTransferTaskQueue,
	}

	_, errW := c.temporalClient.ExecuteWorkflow(
		context.Background(),
		workflowOptions,
		workflows.BankToVaultTransfer,
		request,
		event,
	)

	if errW != nil {
		return errW
	}

	return nil
}
