package response

type ScanPayScanResponse struct {
	// Id 回傳RecordId
	Id string `json:"id,omitempty"`
	// Amount 支付金額
	Amount float64 `json:"amount,omitempty"`
	//ExpiredTime 過期時間
	ExpiredTime string `json:"expired_time,omitempty"`
}
