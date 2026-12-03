package injection

import (
	"go.uber.org/dig"

	"github.com/james730922/wallet/service/internal/service/auth"
	"github.com/james730922/wallet/service/internal/service/bank"
	"github.com/james730922/wallet/service/internal/service/deposit"
	"github.com/james730922/wallet/service/internal/service/paycode"
	"github.com/james730922/wallet/service/internal/service/scanpay"
	"github.com/james730922/wallet/service/internal/service/simplifymemberid"
	"github.com/james730922/wallet/service/internal/service/transaction"
	"github.com/james730922/wallet/service/internal/service/user"
	"github.com/james730922/wallet/service/internal/service/wallet"
)

func provideCore(binder *dig.Container) {
	providers := []interface{}{
		bank.NewBank,
		auth.NewAuth,
		wallet.NewWallet,
		user.NewUser,
		transaction.NewTransaction,
		deposit.NewDeposit,
		simplifymemberid.NewSimplifyMemberID,
		paycode.NewPayment,
		scanpay.NewScanPay,
	}
	for _, provider := range providers {
		if err := binder.Provide(provider); err != nil {
			panic(err)
		}
	}
}
