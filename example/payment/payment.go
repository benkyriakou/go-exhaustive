package payment

type Status string

const (
	StatusPending Status = "pending"
	StatusSettled Status = "settled"
	StatusFailed  Status = "failed"
)

type Method int

const (
	MethodCard Method = iota
	MethodBankTransfer
	MethodDirectDebit
)
