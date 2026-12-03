package request

type DepositListRequest struct {
	Paging *PagingRequest `json:"paging,omitempty"`
	Status int64          `json:"status,omitempty" form:"status"`
}
