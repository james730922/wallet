package response

type DepositMethodResponse struct {
	// Methods 轉入方法
	Methods []*DepositMethod `json:"methods,omitempty"`
	// Items 帳號
	Items []*DepositMethodItem `json:"items,omitempty"`
}
