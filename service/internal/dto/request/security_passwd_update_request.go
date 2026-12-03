package request

import (
	"github.com/james730922/wallet/service/internal/dto/enums"
)

type SecurityPasswdUpdateRequest struct {
	//Type 更新方式
	Type enums.SecurityPasswdUpdateType `json:"type,omitempty"`
	// Passwd 密碼
	Passwd string `json:"passwd,omitempty"`
	// NewPasswd 新密碼
	NewPasswd string `json:"new_passwd,omitempty"`
	// Token 忘記密碼：修改密碼要用的 Token
	Token string `json:"token,omitempty"`
}
