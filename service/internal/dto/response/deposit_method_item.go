package response

type DepositMethodItem struct {
	// Id method id
	Id string `json:"id,omitempty"`
	// Accounts 帳號
	Accounts []*DepositAccount `json:"accounts,omitempty"`
}
