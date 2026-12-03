package transaction

func New() *Repositories {
	return &Repositories{
		Transaction: newTransactionRepository(),
	}
}

type Repositories struct {
	Transaction TransactionRepository
}
