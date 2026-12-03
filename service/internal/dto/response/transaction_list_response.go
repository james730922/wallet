package response

type TransactionListResponse struct {
	Paging *PagingResponse        `json:"paging,omitempty"`
	Data   []*TransactionListItem `json:"data,omitempty"`
}
