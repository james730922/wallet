package response

type DepositAccount struct {
	Id string `json:"id,omitempty"`
	// 銀行名稱
	BankName string `json:"bank_name,omitempty"`
	// 銀行圖片
	BankImage string `json:"bank_image,omitempty"`
	// 帳戶姓名
	AccountName string `json:"account_name,omitempty"`
	// 銀行卡號
	AccountNumber string `json:"account_number,omitempty"`
	// 銀行分支
	AccountBranch string `json:"account_branch,omitempty"`
	// 最小額度
	Min float64 `json:"min,omitempty"`
	// 最大額度
	Max float64 `json:"max,omitempty"`
	// QRCode圖片
	QrCode string `json:"qr_code,omitempty"`
}
