package response

type DepositListItem struct {
	// 充值編號
	Id string `json:"id,omitempty"`
	// 申請時間
	AddedTime string `json:"added_time,omitempty"`
	// 變更時間
	UpdateTime string `json:"update_time,omitempty"`
	// 幣別
	CurrencyCode string `json:"currency_code,omitempty"`
	// 充值金額
	Amount float64 `json:"amount,omitempty"`
	// 充值紅利金額
	BonusAmount float64 `json:"bonus_amount,omitempty"`
	// 充值紅利%
	BonusRate float64 `json:"bonus_rate,omitempty"`
	// 充值狀態
	Status string `json:"status,omitempty"`
}
