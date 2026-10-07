package nats

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sampay-bank/constants"
	models "sampay-bank/database/models"
	"sampay-bank/dto"
	"sampay-bank/security"
	"sampay-bank/temporal"
	"sampay-bank/temporal/workflows"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"
	"go.temporal.io/sdk/client"
	"gorm.io/datatypes"
)

const CreateBankAccountSubject = "bank.account.create.requested"

func (c *Client) handleCreateBankAccount(
	ctx context.Context,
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
    case string(constants.EventStatusProcessing):
        return nil

    case string(constants.EventStatusProcessed):
        return c.publishDuplicateEvent(
            ctx,
            existingEvent,
            constants.EventTypeCreateBankAccountDuplicate,
        )

    case string(constants.EventStatusFailed):
        return c.publishDuplicateEvent(
            ctx,
            existingEvent,
            constants.EventTypeCreateBankAccountDuplicate,
        )

    case string(constants.EventStatusPending):
        event = existingEvent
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
	ctx context.Context,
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
	existingEvent, err := c.service.GetEventByEventID(context.Background(), request.EventID)
	if err != nil {
		return err
	}

	var event *models.Event
	if existingEvent != nil {
		switch existingEvent.Status {
		case string(constants.EventStatusPending):
			event = existingEvent

		case string(constants.EventStatusProcessing):
			return nil

		case string(constants.EventStatusProcessed):
			return c.publishDuplicateEvent(
				ctx,
				existingEvent,
				constants.EventTypeBankToBankTransferDuplicate,
			)

		case string(constants.EventStatusFailed):
			return c.publishDuplicateEvent(
				ctx,
				existingEvent,
				constants.EventTypeBankToBankTransferDuplicate,
			)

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

	event, err = c.service.CreateEvent(context.Background(), eventPayload)
	if err != nil {
		return err	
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
	ctx context.Context,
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
	existingEvent, err := c.service.GetEventByEventID(context.Background(), request.EventID)
	if err != nil {
		return err
	}

	var event *models.Event
	if existingEvent != nil {
		switch existingEvent.Status {
		case string(constants.EventStatusPending):
			event = existingEvent

		case string(constants.EventStatusProcessing):
			return nil

		case string(constants.EventStatusProcessed):
			return c.publishDuplicateEvent(
				ctx,
				existingEvent,
				constants.EventTypeWalletToBankTransferDuplicate,
			)

		case string(constants.EventStatusFailed):
			return c.publishDuplicateEvent(
				ctx,
				existingEvent,
				constants.EventTypeWalletToBankTransferDuplicate,
			)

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

	event, err = c.service.CreateEvent(context.Background(), eventPayload)
	if err != nil {
		return err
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
	ctx context.Context,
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
	existingEvent, err := c.service.GetEventByEventID(context.Background(), request.EventID)
	if err != nil {
		return err
	}

	var event *models.Event
	if existingEvent != nil {
		switch existingEvent.Status {
		case string(constants.EventStatusPending):
			event = existingEvent

		case string(constants.EventStatusProcessing):
			return nil

		case string(constants.EventStatusProcessed):
			return c.publishDuplicateEvent(
				ctx,
				existingEvent,
				constants.EventTypeBankToWalletTransferDuplicate,
			)

		case string(constants.EventStatusFailed):
			return c.publishDuplicateEvent(
				ctx,
				existingEvent,
				constants.EventTypeBankToWalletTransferDuplicate,
			)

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

	event, err = c.service.CreateEvent(context.Background(), eventPayload)
	if err != nil {
		return err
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
	ctx context.Context,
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
	existingEvent, err := c.service.GetEventByEventID(context.Background(), request.EventID)
	if err != nil {
		return err
	}

	var event *models.Event
	if existingEvent != nil {
		switch existingEvent.Status {
		case string(constants.EventStatusPending):
			event = existingEvent

		case string(constants.EventStatusProcessing):
			return nil

		case string(constants.EventStatusProcessed):
			return c.publishDuplicateEvent(
				ctx,
				existingEvent,
				constants.EventTypeVaultTopupDuplicate,
			)

		case string(constants.EventStatusFailed):
			return c.publishDuplicateEvent(
				ctx,
				existingEvent,
				constants.EventTypeVaultTopupDuplicate,
			)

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

	event, err = c.service.CreateEvent(context.Background(), eventPayload)
	if err != nil {
		return err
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

func (c *Client) publishDuplicateEvent(
    ctx context.Context,
    event *models.Event,
    eventType constants.EventType,
) error {
    duplicateEvent := &dto.CreateEventRequest{
        EventID:   event.EventID,
        EventType: string(eventType),
        Status:    string(constants.EventStatusPending),
        Direction: string(constants.EventDirectionOutbound),
        Payload:   event.Payload,
    }

    createdEvent, err := c.service.CreateEvent(ctx, duplicateEvent)
    if err != nil {
        return fmt.Errorf("create duplicate event: %w", err)
    }

	jsonPayload, err := json.Marshal(createdEvent)
	if err != nil {
		return fmt.Errorf("marshal duplicate event payload: %w", err)
	}

    if err := c.Publish(
        ctx,
        eventType,
        security.EventEnvelope{
			EventID:   createdEvent.EventID,
			EventType: string(eventType),
			Payload:   json.RawMessage(jsonPayload),
		},
    ); err != nil {
        return fmt.Errorf("publish duplicate event: %w", err)
    }

    if _, err := c.service.UpdateEventStatus(
        ctx,
        createdEvent.EventID,
        string(constants.EventStatusProcessed),
    ); err != nil {
        return fmt.Errorf("mark duplicate event processed: %w", err)
    }

    return nil
}
