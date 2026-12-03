package request

type LoginUpdatePasswdRequest struct {
	// Mobile 手機號碼(ex:15229067700)
	Mobile string `json:"mobile,omitempty"`
	// CountryCode 國碼(ex:+86)
	CountryCode string `json:"country_code,omitempty"`
	// Passwd 密碼
	Passwd string `json:"passwd,omitempty"`
	// NewPasswd 新密碼
	NewPasswd string `json:"new_passwd,omitempty"`
	// ConfirmNewPasswd 再次輸入新密碼
	ConfirmNewPasswd string `json:"confirm_new_passwd,omitempty"`
}
