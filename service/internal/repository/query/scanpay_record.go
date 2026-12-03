package query

import (
	"time"

	"github.com/james730922/wallet/service/internal/entity"
)

type ScanPayRecordUpdate struct {
	ID          *int64                      `json:"id"`           // 掃碼支付RecordID
	Status      *entity.ScanPayRecordStatus `json:"status"`       // 狀態0=待確認 1=交易中 2=已確認 3=已取消 4=失敗作廢
	UpdatedTime *time.Time                  `json:"updated_time"` // 修改時間
	Remarks     *string                     `json:"remarks"`      // 狀態變更原因
}
