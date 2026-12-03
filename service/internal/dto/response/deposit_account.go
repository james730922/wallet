package response

type DepositAccount struct {
	Id string `json:"id,omitempty"`
	// BankName 銀行名稱
	BankName string `json:"bank_name,omitempty"`
	// BankImage 銀行圖片
	BankImage string `json:"bank_image,omitempty"`
	// AccountName 帳戶姓名
	AccountName string `json:"account_name,omitempty"`
	// AccountNumber 銀行卡號
	AccountNumber string `json:"account_number,omitempty"`
	// AccountBranch 銀行分支
	AccountBranch string `json:"account_branch,omitempty"`
	// Min 最小額度
	Min float64 `json:"min,omitempty"`
	// Max 最大額度
	Max float64 `json:"max,omitempty"`
	// QrCode QRCode圖片
	QrCode string `json:"qr_code,omitempty"`
}
