package response

type ErrorResponse struct {
	// Code 錯誤代碼
	Code string `json:"code,omitempty"`
	// Message 錯誤訊息
	Message string `json:"message,omitempty"`
}
