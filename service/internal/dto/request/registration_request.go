package request

import (
	"github.com/james730922/wallet/service/internal/dto/enums"
)

type RegistrationRequest struct {
	// 手機號碼(ex:15229067700)
	Mobile string `json:"mobile,omitempty"`
	// 國碼(ex:+86)
	CountryCode string `json:"country_code,omitempty"`
	// 密碼
	Passwd string `json:"passwd,omitempty"`
	// 再次輸入密碼
	ConfirmPasswd string `json:"confirm_passwd,omitempty"`
	// qq acount
	QqAcount string `json:"qq_acount,omitempty"`
	// chinese name
	Name string `json:"name,omitempty"`
	// 邀請碼
	InviteCode string `json:"invite_code,omitempty"`
	// 邀請碼錯誤是否忽略
	Mode enums.RegistrationMode `json:"mode,omitempty"`
}
