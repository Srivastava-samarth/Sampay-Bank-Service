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
	EventTypeBankAccountCreated      EventType = "bank.sampay.account.created"
	EventTypeBankAccountCreateFailed EventType = "bank.sampay.account.create.failed"
	EventTypeBankTransferCompleted   EventType = "bank.sampay.transfer.completed"
	EventTypeBankTransferFailed      EventType = "bank.sampay.transfer.failed"
)
