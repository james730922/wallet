package response

type PagingResponse struct {
	// PageIndex page index
	PageIndex int32 `json:"page_index,omitempty"`
	// PageSize page size
	PageSize int32 `json:"page_size,omitempty"`
	// TotalPage 總頁數
	TotalPage int32 `json:"total_page,omitempty"`
	// TotalRow 總筆數
	TotalRow int64 `json:"total_row,omitempty"`
}
