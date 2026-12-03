package enums

type TransactionClassType int32

const (
	TransactionClassTypeAll            TransactionClassType = 0
	TransactionClassTypeDeposit        TransactionClassType = 3
	TransactionClassTypeScanpay        TransactionClassType = 4
	TransactionClassTypeReceivePayment TransactionClassType = 5
)
