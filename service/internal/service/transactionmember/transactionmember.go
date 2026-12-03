package transactionmember

import (
	"sync"

	"go.uber.org/dig"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/service/simplifymemberid"
	"github.com/james730922/wallet/service/internal/service/transaction"
)

var (
	packet transactionMemberSet
	once   sync.Once
	ptr    *transactionMember
)

func NewTransactionMember(set transactionMemberSet) transactionMember {
	once.Do(func() {
		packet = set

		ptr = &transactionMember{
			Member: newMember(),
		}
	})

	return *ptr
}

type transactionMemberSet struct {
	dig.In

	DB               *gorm.DB
	Transaction      transaction.ICommon
	SimplifyMemberID simplifymemberid.ISimplifyMemberID
}

type transactionMember struct {
	dig.Out

	Member IMember
}
