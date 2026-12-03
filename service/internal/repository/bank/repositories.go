package bank

func New() *Repositories {
	return &Repositories{
		Bank:     newBankRepository(),
		Category: newCategoryRepository(),
	}
}

type Repositories struct {
	Bank     BankRepository
	Category CategoryRepository
}
