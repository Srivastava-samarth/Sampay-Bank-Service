package constants

const (
	BankName = "SamPay Bank"
	IFSCCode = "SAMP5917AY"
)

type BankAccountStatus string

const (
	BankAccountStatusActive   BankAccountStatus = "active"
	BankAccountStatusInactive BankAccountStatus = "inactive"
)

const (
	CreateBankAccountSubject = "bank.account.create.requested"
	BankAccountCreatedSubject = "bank.account.created"
)
