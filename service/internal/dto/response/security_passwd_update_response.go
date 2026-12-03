package response

type SecurityPasswdUpdateResponse struct {
	// 狀態 0=失敗 1=成功
	Status int32 `json:"status,omitempty"`
}
