package request

import (
	"github.com/james730922/wallet/service/internal/dto/enums"
)

type RegistrationRequest struct {
	// Mobile 手機號碼(ex:15229067700)
	Mobile string `json:"mobile,omitempty"`
	// CountryCode 國碼(ex:+86)
	CountryCode string `json:"country_code,omitempty"`
	// Passwd 密碼
	Passwd string `json:"passwd,omitempty"`
	// ConfirmPasswd 再次輸入密碼
	ConfirmPasswd string `json:"confirm_passwd,omitempty"`
	// QqAcount qq acount
	QqAcount string `json:"qq_acount,omitempty"`
	// Name chinese name
	Name string `json:"name,omitempty"`
	// InviteCode 邀請碼
	InviteCode string `json:"invite_code,omitempty"`
	// Mode 邀請碼錯誤是否忽略
	Mode enums.RegistrationMode `json:"mode,omitempty"`
}
