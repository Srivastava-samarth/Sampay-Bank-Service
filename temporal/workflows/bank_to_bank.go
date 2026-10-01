package workflows

import (
	"fmt"
	"sampay-bank/constants"
	models "sampay-bank/database/models"
	"sampay-bank/dto"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func BankToBankTransfer(
	ctx workflow.Context,
	request *dto.CreateBankToBankTransferEvent,
	event *models.Event,
) (*dto.CreateBankToBankResponse, error) {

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
		"CreateTransfer",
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

		errPublish := workflow.ExecuteActivity(
			failureCtx,
			"PublishBankTransferFailed",
			event.ID,
		).Get(failureCtx, nil)

		if errPublish != nil {
			return nil, fmt.Errorf(
				"transfer failed but failed to notify SamPay: %w",
				errPublish,
			)
		}

		return nil, err
	}

	var result dto.CreateBankToBankResponse

	err = workflow.ExecuteActivity(
		ctx,
		"ExecuteBankToBankTransfer",
		transfer.ID,
		request,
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

		errPublish := workflow.ExecuteActivity(
			failureCtx,
			"PublishBankTransferFailed",
			event.ID,
		).Get(failureCtx, nil)

		if errPublish != nil {
			return nil, fmt.Errorf(
				"transfer failed but failed to notify SamPay: %w",
				errPublish,
			)
		}

		return nil, err
	}

	// Money movement succeeded.
	// Only publishing remains.
	err = workflow.ExecuteActivity(
		ctx,
		"PublishBankTransferCompleted",
		result.OutboundEventID,
	).Get(ctx, nil)

	if err != nil {
		return nil, fmt.Errorf(
			"publish bank transfer completed event: %w",
			err,
		)
	}

	return &result, nil
}
