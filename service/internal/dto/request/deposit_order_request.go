package request

type DepositOrderRequest struct {
	// AccountId 轉入帳號ID
	AccountId string `json:"account_id,omitempty"`
	// Amount 轉入金額
	Amount float64 `json:"amount,omitempty"`
	// PayName 入款人戶名
	PayName string `json:"pay_name,omitempty"`
}
