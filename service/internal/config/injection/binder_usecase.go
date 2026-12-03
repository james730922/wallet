package injection

import (
	"go.uber.org/dig"

	"github.com/james730922/wallet/service/internal/service/scanpaymember"
	"github.com/james730922/wallet/service/internal/service/transactionmember"
)

func provideUsecase(binder *dig.Container) {
	providers := []interface{}{
		scanpaymember.NewScanPay,
		transactionmember.NewTransactionMember,
	}
	for _, provider := range providers {
		if err := binder.Provide(provider); err != nil {
			panic(err)
		}
	}
}
