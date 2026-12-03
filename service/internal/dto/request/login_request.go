package request

type LoginRequest struct {
	// 手機號碼(ex:15229067700)
	Mobile string `json:"mobile,omitempty"`
	// 國碼(ex:+86)
	CountryCode string `json:"country_code,omitempty"`
	// 密碼
	Passwd string `json:"passwd,omitempty"`
}
