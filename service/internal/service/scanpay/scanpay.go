package scanpay

import (
	"sync"

	"github.com/bwmarrin/snowflake"
	"go.uber.org/dig"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/service/paycode"
	"github.com/james730922/wallet/service/internal/service/transaction"
)

var (
	once   sync.Once
	packet scanPaySet
	self   *scanPay
)

const (
	journalContentAdd     = "新增扫码交易"
	journalContentSuccess = "扫码交易完成"
	journalContentFailure = "扫码交易失败"
)

func NewScanPay(set scanPaySet) scanPay {
	once.Do(func() {
		packet = set

		initRepositories()

		self = &scanPay{
			ScanPayCommon: newScanPayCommon(),
			Record:        newRecordCommon(),
			Reconciler:    newScanPayReconciler(),
		}
	})

	return *self
}

type scanPaySet struct {
	dig.In

	DB          *gorm.DB
	Node        *snowflake.Node
	PayCode     paycode.IScanPay
	Transaction transaction.IScanPayCommon
}

type scanPay struct {
	dig.Out
	ScanPayCommon IScanPayCommon
	Record        IRecordCommon
	Reconciler    IReconciler
}
