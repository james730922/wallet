package response

type SecurityPasswdFirstUseResponse struct {
	// 狀態 0=非首次 1=首次
	Status int32 `json:"status,omitempty"`
}
