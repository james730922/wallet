package response

type DepositMethod struct {
	// method id
	Id string `json:"id,omitempty"`
	// 中文名稱
	Name string `json:"name,omitempty"`
	// 轉入方式
	Type string `json:"type,omitempty"`
	// 圖片網址
	Icon string `json:"icon,omitempty"`
}
