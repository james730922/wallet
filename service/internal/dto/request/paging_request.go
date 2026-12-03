package request

type PagingRequest struct {
	// PageIndex page index
	PageIndex int32 `json:"page_index,omitempty" form:"page_index"`
	// PageSize page size
	PageSize int32 `json:"page_size,omitempty" form:"page_size"`
}

func (m *PagingRequest) GetPageIndex() int32 {
	if m != nil {
		return m.PageIndex
	}
	return 0
}

func (m *PagingRequest) GetPageSize() int32 {
	if m != nil {
		return m.PageSize
	}
	return 0
}
