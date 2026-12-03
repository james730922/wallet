package response

type ScanPayAddPayResponse struct {
	// Status 交易結果 0=失敗 1=成功
	Status int32 `json:"status,omitempty"`
	// Amount 支付金額
	Amount float64 `json:"amount,omitempty"`
	// Remark 註記
	Remark string `json:"remark,omitempty"`
}
