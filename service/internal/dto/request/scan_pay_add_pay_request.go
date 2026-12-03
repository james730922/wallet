package request

type ScanPayAddPayRequest struct {
	// Id APP回傳RecordId
	Id string `json:"id,omitempty"`
	// Amount 支付金額
	Amount float64 `json:"amount,omitempty"`
	// Passwd 支付密碼
	Passwd string `json:"passwd,omitempty"`
}
