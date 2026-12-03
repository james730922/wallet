package response

type DepositMethodResponse struct {
	// 轉入方法
	Methods []*DepositMethod `json:"methods,omitempty"`
	// 帳號
	Items []*DepositMethodItem `json:"items,omitempty"`
}
