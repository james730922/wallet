package response

type BankListResponse struct {
	// Data 資料
	Data []*BankListItem `json:"data,omitempty"`
}
