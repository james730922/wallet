package response

type DepositMethodItem struct {
	// method id
	Id string `json:"id,omitempty"`
	// 帳號
	Accounts []*DepositAccount `json:"accounts,omitempty"`
}
