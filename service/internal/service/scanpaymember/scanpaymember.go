package scanpaymember

import (
	"sync"

	"go.uber.org/dig"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/service/paycode"
	"github.com/james730922/wallet/service/internal/service/scanpay"
	"github.com/james730922/wallet/service/internal/service/user"
)

var (
	once   sync.Once
	packet scanPaySet
	self   *scanPayOut
)

func NewScanPay(set scanPaySet) scanPayOut {
	once.Do(func() {
		packet = set

		self = &scanPayOut{
			ScanPayMember: newScanPayMember(),
		}
	})
	return *self
}

type scanPaySet struct {
	dig.In
	DB            *gorm.DB
	ScanPayRecord scanpay.IRecordCommon
	ScanPayCommon scanpay.IScanPayCommon
	PayCode       paycode.IScanPay
	UserMember    user.IMemberCommon
	MemberLevel   user.IMemberLevelCommon
}

type scanPayOut struct {
	dig.Out
	ScanPayMember IMember
}
