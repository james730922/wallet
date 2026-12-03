package request

type ScanPayAddPayRequest struct {
	// APP回傳RecordId
	Id string `json:"id,omitempty"`
	// 支付金額
	Amount float64 `json:"amount,omitempty"`
	// 支付密碼
	Passwd string `json:"passwd,omitempty"`
}
