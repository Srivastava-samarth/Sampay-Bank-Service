package constants

type TransferStatus string

const (
    TransferStatusPending   TransferStatus = "pending"
    TransferStatusProcessing TransferStatus = "processing"
    TransferStatusCompleted TransferStatus = "completed"
    TransferStatusFailed    TransferStatus = "failed"
)

type TransferType string

const (
    TransferTypeBankTransfer TransferType = "transfer"
    TransferTypeBankDebit    TransferType = "bank_debit"
    TransferTypeBankCredit   TransferType = "bank_credit"
    TransferTypeVaultTopup   TransferType = "vault_topup"
)