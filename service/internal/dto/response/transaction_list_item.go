package response

type TransactionListItem struct {
	// Id 編號
	Id string `json:"id,omitempty"`
	// Class 類別
	Class string `json:"class,omitempty"`
	// SourceType 來源
	SourceType string `json:"source_type,omitempty"`
	// Amount 金額
	Amount float64 `json:"amount,omitempty"`
	// ChangedBalance 變動後可用餘額
	ChangedBalance float64 `json:"changed_balance,omitempty"`
	// AddedTime 時間
	AddedTime string `json:"added_time,omitempty"`
	// BrandName 品牌名稱
	BrandName string `json:"brand_name,omitempty"`
}
