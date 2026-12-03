package request

type SecurityPasswdForgetRequest struct {
	// 手機號碼(ex:15229067700)
	Mobile string `json:"mobile,omitempty"`
	// qq account
	QqAccount string `json:"qq_account,omitempty"`
	// chinese name
	Name string `json:"name,omitempty"`
	// 登入密碼
	LoginPasswd string `json:"login_passwd,omitempty"`
}
