package response

type SecurityPasswdForgetResponse struct {
	// Status 狀態 0=失敗 1=成功
	Status int32 `json:"status,omitempty"`
	// Token 密碼金鑰
	Token string `json:"token,omitempty"`
}
