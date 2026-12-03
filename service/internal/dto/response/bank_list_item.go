package response

type BankListItem struct {
	// 銀行編號
	Code string `json:"code,omitempty"`
	// 名稱
	Name string `json:"name,omitempty"`
	// 圖片位置
	Image string `json:"image,omitempty"`
}
