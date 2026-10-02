package constants

type LedgerTransactionType string

const (
	LedgerTypeTransfer   LedgerTransactionType = "transfer"
	LedgerTypeBankDebit  LedgerTransactionType = "bank_debit"
	LedgerTypeBankCredit LedgerTransactionType = "bank_credit"
)

type LedgerEntryType string

const (
	LedgerEntryDebit  LedgerEntryType = "debit"
	LedgerEntryCredit LedgerEntryType = "credit"
)

type LedgerAccountType string

const (
	LedgerAccountBankAccount LedgerAccountType = "bank_account"
	LedgerAccountVault       LedgerAccountType = "vault"
	LedgerAccountWallet      LedgerAccountType = "wallet"
)
