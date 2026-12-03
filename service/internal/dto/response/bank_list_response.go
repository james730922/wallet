package response

type BankListResponse struct {
	// 資料
	Data []*BankListItem `json:"data,omitempty"`
}
