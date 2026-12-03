package response

type PagingResponse struct {
	// page index
	PageIndex int32 `json:"page_index,omitempty"`
	// page size
	PageSize int32 `json:"page_size,omitempty"`
	// 總頁數
	TotalPage int32 `json:"total_page,omitempty"`
	// 總筆數
	TotalRow int64 `json:"total_row,omitempty"`
}
