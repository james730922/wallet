package response

type ErrorResponse struct {
	// 錯誤代碼
	Code string `json:"code,omitempty"`
	// 錯誤訊息
	Message string `json:"message,omitempty"`
}
