package wallet

func New() *Repositories {
	return &Repositories{
		Wallet:  newWalletRepository(),
		Journal: newJournalRepository(),
	}
}

type Repositories struct {
	Wallet  WalletRepository
	Journal JournalRepository
}
