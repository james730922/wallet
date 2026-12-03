package response

type LoginUpdatePasswdResponse struct {
	// Token 證書
	Token string `json:"token,omitempty"`
	// Mobile 手機號碼(ex:15229067700)
	Mobile string `json:"mobile,omitempty"`
	// CountryCode 國碼(ex:+86)
	CountryCode string `json:"country_code,omitempty"`
}
