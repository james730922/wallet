package response

type TransactionListItem struct {
	// 編號
	Id string `json:"id,omitempty"`
	// 類別
	Class string `json:"class,omitempty"`
	// 來源
	SourceType string `json:"source_type,omitempty"`
	// 金額
	Amount float64 `json:"amount,omitempty"`
	// 變動後可用餘額
	ChangedBalance float64 `json:"changed_balance,omitempty"`
	// 時間
	AddedTime string `json:"added_time,omitempty"`
	// 品牌名稱
	BrandName string `json:"brand_name,omitempty"`
}
