package workflows

import (
	"fmt"
	"log"
	"sampay-bank/dto"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func CreateBankAccountFlow(
	ctx workflow.Context,
	request *dto.CreateBankAccountEvent,
) (*dto.CreateBankAccountResult, error) {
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

	

	var result dto.CreateBankAccountResult

	log.Println("starting timer for 10 seconds")
	workflow.Sleep(ctx, 10*time.Second)

	// Business operation.
	err := workflow.ExecuteActivity(
		ctx,
		"CreateBankAccount",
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

		if errFailed := workflow.ExecuteActivity(
			failureCtx,
			"MarkEventFailed",
			request.EventID,
		).Get(failureCtx, nil); errFailed != nil {
			return nil, fmt.Errorf(
				"create bank account failed: %v; mark event failed: %w",
				err,
				errFailed,
			)
		}

		failedEventPayload := &dto.BankAccountEventFailedResponsePayload{
			RequestedEventID: request.EventID,
			FailureReason:    err.Error(),
		}

		errPublishEvent := workflow.ExecuteActivity(
			failureCtx,
			"PublishBankAccountFailed",
			failedEventPayload,
		).Get(failureCtx, nil)

		if errPublishEvent != nil {
			return nil, fmt.Errorf(
				"publish bank account failed event: %w",
				err,
			)
		}

		return nil, err
	}

	// create event outgoing payload
	outgoingPayload := &dto.BankAccountEventResponsePayload{
		EventID:          result.OutboundEvent.EventID,
		RequestedEventID: request.EventID,
		BankAccountID:    result.BankAccountID,
		Payload:          result.OutboundEvent.Payload,
	}

	// Account was successfully created.
	err = workflow.ExecuteActivity(
		ctx,
		"PublishBankAccountCreated",
		outgoingPayload,
	).Get(ctx, nil)

	if err != nil {
		return nil, fmt.Errorf(
			"publish bank account created event: %w",
			err,
		)
	}

	return &result, nil
}
