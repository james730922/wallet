package response

type ScanPayScanResponse struct {
	// 回傳RecordId
	Id string `json:"id,omitempty"`
	// 支付金額
	Amount float64 `json:"amount,omitempty"`
	//過期時間
	ExpiredTime string `json:"expired_time,omitempty"`
}
