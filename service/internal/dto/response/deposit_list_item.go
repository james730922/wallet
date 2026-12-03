package response

type DepositListItem struct {
	// Id 充值編號
	Id string `json:"id,omitempty"`
	// AddedTime 申請時間
	AddedTime string `json:"added_time,omitempty"`
	// UpdateTime 變更時間
	UpdateTime string `json:"update_time,omitempty"`
	// CurrencyCode 幣別
	CurrencyCode string `json:"currency_code,omitempty"`
	// Amount 充值金額
	Amount float64 `json:"amount,omitempty"`
	// BonusAmount 充值紅利金額
	BonusAmount float64 `json:"bonus_amount,omitempty"`
	// BonusRate 充值紅利%
	BonusRate float64 `json:"bonus_rate,omitempty"`
	// Status 充值狀態
	Status string `json:"status,omitempty"`
}
