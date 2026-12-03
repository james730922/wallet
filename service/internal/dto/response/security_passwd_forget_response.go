package response

type SecurityPasswdForgetResponse struct {
	// 狀態 0=失敗 1=成功
	Status int32 `json:"status,omitempty"`
	// 密碼金鑰
	Token string `json:"token,omitempty"`
}
