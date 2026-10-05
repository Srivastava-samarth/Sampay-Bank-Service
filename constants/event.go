package constants

type EventDirection string

const (
	EventDirectionInbound  EventDirection = "inbound"
	EventDirectionOutbound EventDirection = "outbound"
)

type EventStatus string

const (
	EventStatusPending    EventStatus = "pending"
	EventStatusProcessing EventStatus = "processing"
	EventStatusProcessed  EventStatus = "processed"
	EventStatusFailed     EventStatus = "failed"
)

type EventType string

const (
	EventTypeBankAccountCreated            EventType = "bank.sampay.account.created"
	EventTypeBankAccountCreateFailed       EventType = "bank.sampay.account.create.failed"
	EventTypeBankTransferCompleted         EventType = "bank.sampay.transfer.completed"
	EventTypeBankTransferFailed            EventType = "bank.sampay.transfer.failed"
	EventTypeWalletToBankTransferCompleted EventType = "bank.sampay.wallet.to.bank.transfer.completed"
	EventTypeWalletToBankTransferFailed    EventType = "bank.sampay.wallet.to.bank.transfer.failed"
	EventTypeBankToWalletTransferCompleted EventType = "bank.sampay.bank.to.wallet.transfer.completed"
	EventTypeBankToWalletTransferFailed    EventType = "bank.sampay.bank.to.wallet.transfer.failed"
	EventTypeCreateBankAccountDuplicate    EventType = "bank.sampay.create.bank.account.duplicate"
	EventTypeBankToBankTransferDuplicate   EventType = "bank.sampay.bank.to.bank.transfer.duplicate"
	EventTypeWalletToBankTransferDuplicate EventType = "bank.sampay.wallet.to.bank.transfer.duplicate"
	EventTypeBankToWalletTransferDuplicate EventType = "bank.sampay.bank.to.wallet.transfer.duplicate"
	EventTypeVaultTopupDuplicate           EventType = "bank.sampay.vault.topup.duplicate"
	EventTypeVaultTopupCompleted           EventType = "bank.sampay.vault.topup.completed"
	EventTypeVaultTopupFailed              EventType = "bank.sampay.vault.topup.failed"
)
