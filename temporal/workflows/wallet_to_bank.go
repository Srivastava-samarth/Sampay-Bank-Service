package workflows

import (
	"fmt"
	"sampay-bank/constants"
	models "sampay-bank/database/models"
	"sampay-bank/dto"
	"time"

	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func WalletToBankTransfer(
	ctx workflow.Context,
	request *dto.CreateWalletToBankCreditEvent,
	event *models.Event,
) (*dto.CreateTransferWorkflowResponse, error) {

	activityOptions := workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    2 * time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    30 * time.Second,
			MaximumAttempts:    5,
		},
	}

	ctx = workflow.WithActivityOptions(ctx, activityOptions)

	var transfer *models.Transfer

	err := workflow.ExecuteActivity(
		ctx,
		"CreateWalletToBankTransfer",
		request,
	).Get(ctx, &transfer)

	if err != nil {
		failureCtx := workflow.WithActivityOptions(
			ctx,
			workflow.ActivityOptions{
				StartToCloseTimeout: time.Minute,
				RetryPolicy: &temporal.RetryPolicy{
					InitialInterval:    time.Second,
					BackoffCoefficient: 2.0,
					MaximumInterval:    10 * time.Second,
					MaximumAttempts:    3,
				},
			},
		)

		errUE := workflow.ExecuteActivity(
			failureCtx,
			"MarkEventFailed",
			event.EventID,
			constants.EventStatusFailed,
		).Get(failureCtx, nil)
		if errUE != nil {
			return nil, fmt.Errorf(
				"transfer failed but failed to mark event as failed: %w",
				errUE,
			)
		}

		outgoingEventFailedPayload := &dto.TransferWorkflowEventFailedResponsePayload{
			RequestedEventID: event.EventID,
			TransferID:       uuid.Nil,
			FailureReason:    err.Error(),
		}

		errPublish := workflow.ExecuteActivity(
			failureCtx,
			"PublishBankTransferFailed",
			outgoingEventFailedPayload,
			constants.EventTypeWalletToBankTransferFailed,
		).Get(failureCtx, nil)

		if errPublish != nil {
			return nil, fmt.Errorf(
				"transfer failed but failed to notify SamPay: %w",
				errPublish,
			)
		}

		return nil, err
	}

	var result dto.CreateWorkflowTransferResult

	err = workflow.ExecuteActivity(
		ctx,
		"ExecuteWalletToBankTransfer",
		transfer.ID,
		request,
		event,
	).Get(ctx, &result)

	if err != nil {
		failureCtx := workflow.WithActivityOptions(
			ctx,
			workflow.ActivityOptions{
				StartToCloseTimeout: time.Minute,
				RetryPolicy: &temporal.RetryPolicy{
					InitialInterval:    time.Second,
					BackoffCoefficient: 2.0,
					MaximumInterval:    10 * time.Second,
					MaximumAttempts:    3,
				},
			},
		)

		errFailed := workflow.ExecuteActivity(
			failureCtx,
			"UpdateTransferStatus",
			transfer.ID,
			constants.TransferStatusFailed,
		).Get(failureCtx, nil)

		if errFailed != nil {
			return nil, fmt.Errorf(
				"transfer failed: %v; mark transfer failed: %w",
				err,
				errFailed,
			)
		}

		errUE := workflow.ExecuteActivity(
			failureCtx,
			"MarkEventFailed",
			event.EventID,
			constants.EventStatusFailed,
		).Get(failureCtx, nil)
		if errUE != nil {
			return nil, fmt.Errorf(
				"transfer failed but failed to mark event as failed: %w",
				errUE,
			)
		}

		outgoingEventFailedPayload := &dto.TransferWorkflowEventFailedResponsePayload{
			RequestedEventID: event.EventID,
			TransferID:       transfer.ID,
			FailureReason:    err.Error(),
		}

		errPublish := workflow.ExecuteActivity(
			failureCtx,
			"PublishBankTransferFailed",
			outgoingEventFailedPayload,
			constants.EventTypeWalletToBankTransferFailed,
		).Get(failureCtx, nil)

		if errPublish != nil {
			return nil, fmt.Errorf(
				"transfer failed but failed to notify SamPay: %w",
				errPublish,
			)
		}

		return nil, err
	}

	outgoingEventPayload := &dto.TransferWorkflowEventResponsePayload{
		EventID:          result.EventID,
		RequestedEventID: event.EventID,
		TransferID:       result.Transfer.ID,
		Payload:          result.OutboundEvent.Payload,
	}

	// Money movement succeeded.
	// Only publishing remains.
	err = workflow.ExecuteActivity(
		ctx,
		"PublishBankTransferCompleted",
		outgoingEventPayload,
		constants.EventTypeWalletToBankTransferCompleted,
	).Get(ctx, nil)

	if err != nil {
		return nil, fmt.Errorf(
			"publish bank transfer completed event: %w",
			err,
		)
	}

	response := &dto.CreateTransferWorkflowResponse{
		EventID:         request.EventID,
		OutboundEventID: result.OutboundEvent.ID,
		TransferID:      result.Transfer.ID,
		Status:          string(constants.TransferStatusCompleted),
	}

	return response, nil
}
