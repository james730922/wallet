package response

type BankListItem struct {
	// Code 銀行編號
	Code string `json:"code,omitempty"`
	// Name 名稱
	Name string `json:"name,omitempty"`
	// Image 圖片位置
	Image string `json:"image,omitempty"`
}
