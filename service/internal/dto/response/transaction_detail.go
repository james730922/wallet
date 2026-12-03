package response

type TransactionDetail struct {
	// 編號
	Id string `json:"id,omitempty"`
	// 會員編號
	MemberId string `json:"member_id,omitempty"`
	// 來源
	SourceType string `json:"source_type,omitempty"`
	// 來源id
	SourceId string `json:"source_id,omitempty"`
	// 金額
	Amount float64 `json:"amount,omitempty"`
	// 原資產
	CurrentTotalAmount float64 `json:"current_total_amount,omitempty"`
	// 變動後資產
	ChangedTotalAmount float64 `json:"changed_total_amount,omitempty"`
	// 原可用餘額
	CurrentBalance float64 `json:"current_balance,omitempty"`
	// 變動後可用餘額
	ChangedBalance float64 `json:"changed_balance,omitempty"`
	// 時間
	AddedTime string `json:"added_time,omitempty"`
	// 備註
	Remarks string `json:"remarks,omitempty"`
	// 銀行名稱
	BankName string `json:"bank_name,omitempty"`
	// 銀行卡號
	CardNumber string `json:"card_number,omitempty"`
}
