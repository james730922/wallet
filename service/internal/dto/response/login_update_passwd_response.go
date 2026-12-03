package response

type LoginUpdatePasswdResponse struct {
	// 證書
	Token string `json:"token,omitempty"`
	// 手機號碼(ex:15229067700)
	Mobile string `json:"mobile,omitempty"`
	// 國碼(ex:+86)
	CountryCode string `json:"country_code,omitempty"`
}
