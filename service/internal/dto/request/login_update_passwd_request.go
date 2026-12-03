package request

type LoginUpdatePasswdRequest struct {
	// 手機號碼(ex:15229067700)
	Mobile string `json:"mobile,omitempty"`
	// 國碼(ex:+86)
	CountryCode string `json:"country_code,omitempty"`
	// 密碼
	Passwd string `json:"passwd,omitempty"`
	// 新密碼
	NewPasswd string `json:"new_passwd,omitempty"`
	// 再次輸入新密碼
	ConfirmNewPasswd string `json:"confirm_new_passwd,omitempty"`
}
