package request

type SecurityPasswdIdentifierRequest struct {
	// 安全密碼
	Passwd string `json:"passwd,omitempty"`
}
