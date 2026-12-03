package response

type TransactionDetail struct {
	// Id 編號
	Id string `json:"id,omitempty"`
	// MemberId 會員編號
	MemberId string `json:"member_id,omitempty"`
	// SourceType 來源
	SourceType string `json:"source_type,omitempty"`
	// SourceId 來源id
	SourceId string `json:"source_id,omitempty"`
	// Amount 金額
	Amount float64 `json:"amount,omitempty"`
	// CurrentTotalAmount 原資產
	CurrentTotalAmount float64 `json:"current_total_amount,omitempty"`
	// ChangedTotalAmount 變動後資產
	ChangedTotalAmount float64 `json:"changed_total_amount,omitempty"`
	// CurrentBalance 原可用餘額
	CurrentBalance float64 `json:"current_balance,omitempty"`
	// ChangedBalance 變動後可用餘額
	ChangedBalance float64 `json:"changed_balance,omitempty"`
	// AddedTime 時間
	AddedTime string `json:"added_time,omitempty"`
	// Remarks 備註
	Remarks string `json:"remarks,omitempty"`
	// BankName 銀行名稱
	BankName string `json:"bank_name,omitempty"`
	// CardNumber 銀行卡號
	CardNumber string `json:"card_number,omitempty"`
}
