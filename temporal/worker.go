package temporal

import (
	"sampay-bank/temporal/activities"
	"sampay-bank/temporal/workflows"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

const (
	BankAccountCreationTaskQueue = "BANK_ACCOUNT_CREATION_FLOW"
	BankToBankTransferTaskQueue = "BANK_TO_BANK_TRASFER_FLOW"
	WalletToBankTransferTaskQueue = "WALLET_TO_BANK_TRANSFER_FLOW"
	BankToWalletTransferTaskQueue = "BANK_TO_WALLET_TRANSFER_FLOW"
	BankToVaultTransferTaskQueue = "BANK_TO_VAULT_TRANSFER_FLOW"
)

type WorkerConfig struct {
	TaskQueue string
	Register  func(worker.Worker)
}

func StartWorkers(
	temporalClient client.Client,
	activityRegistry *activities.Registry,
) []worker.Worker {

	configs := []WorkerConfig{
		{
			TaskQueue: BankAccountCreationTaskQueue,
			Register: func(w worker.Worker) {
				w.RegisterWorkflow(workflows.CreateBankAccountFlow)

				w.RegisterActivity(activityRegistry.CreateBankAccount)
				w.RegisterActivity(activityRegistry.MarkEventFailed)
				w.RegisterActivity(activityRegistry.PublishBankAccountCreated)
			},
		},
		{
			TaskQueue: BankToBankTransferTaskQueue,
			Register: func(w worker.Worker) {
				w.RegisterWorkflow(workflows.BankToBankTransfer)

				w.RegisterActivity(activityRegistry.CreateTransfer)
				w.RegisterActivity(activityRegistry.ExecuteBankToBankTransfer)
				w.RegisterActivity(activityRegistry.UpdateTransferStatus)
				w.RegisterActivity(activityRegistry.PublishBankTransferCompleted)
				w.RegisterActivity(activityRegistry.PublishBankTransferFailed)
				w.RegisterActivity(activityRegistry.MarkEventFailed)
			},
		},
		{
			TaskQueue: WalletToBankTransferTaskQueue,
			Register: func(w worker.Worker) {
				w.RegisterWorkflow(workflows.WalletToBankTransfer)

				w.RegisterActivity(activityRegistry.CreateWalletToBankTransfer)
				w.RegisterActivity(activityRegistry.ExecuteWalletToBankTransfer)
				w.RegisterActivity(activityRegistry.UpdateTransferStatus)
				w.RegisterActivity(activityRegistry.PublishBankTransferCompleted)
				w.RegisterActivity(activityRegistry.PublishBankTransferFailed)
				w.RegisterActivity(activityRegistry.MarkEventFailed)
			},
		},
		{
			TaskQueue: BankToWalletTransferTaskQueue,
			Register: func(w worker.Worker) {
				w.RegisterWorkflow(workflows.BankToWalletTransfer)
				w.RegisterActivity(activityRegistry.CreateBankToWalletTransfer)
				w.RegisterActivity(activityRegistry.ExecuteBankToWalletTransfer)
				w.RegisterActivity(activityRegistry.UpdateTransferStatus)
				w.RegisterActivity(activityRegistry.PublishBankTransferCompleted)
				w.RegisterActivity(activityRegistry.PublishBankTransferFailed)
				w.RegisterActivity(activityRegistry.MarkEventFailed)
			},
		},
		{
			TaskQueue: BankToVaultTransferTaskQueue,
			Register: func(w worker.Worker) {
				w.RegisterWorkflow(workflows.BankToVaultTransfer)
				w.RegisterActivity(activityRegistry.CreateBankToVaultTransfer)
				w.RegisterActivity(activityRegistry.ExecuteBankToVaultTransfer)
				w.RegisterActivity(activityRegistry.UpdateTransferStatus)
				w.RegisterActivity(activityRegistry.PublishBankTransferCompleted)
				w.RegisterActivity(activityRegistry.PublishBankTransferFailed)
				w.RegisterActivity(activityRegistry.MarkEventFailed)
			},
		},
	}

	workers := make([]worker.Worker, 0, len(configs))

	for _, cfg := range configs {
		w := worker.New(
			temporalClient,
			cfg.TaskQueue,
			worker.Options{},
		)

		cfg.Register(w)
		workers = append(workers, w)
	}

	return workers
}
