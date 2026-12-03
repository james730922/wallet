package request

type SecurityPasswdForgetRequest struct {
	// Mobile 手機號碼(ex:15229067700)
	Mobile string `json:"mobile,omitempty"`
	// QqAccount qq account
	QqAccount string `json:"qq_account,omitempty"`
	// Name chinese name
	Name string `json:"name,omitempty"`
	// LoginPasswd 登入密碼
	LoginPasswd string `json:"login_passwd,omitempty"`
}
