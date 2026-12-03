package response

type DepositListResponse struct {
	Paging *PagingResponse    `json:"paging,omitempty"`
	Data   []*DepositListItem `json:"data,omitempty"`
}
