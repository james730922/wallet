package response

type DepositMethod struct {
	// Id method id
	Id string `json:"id,omitempty"`
	// Name 中文名稱
	Name string `json:"name,omitempty"`
	// Type 轉入方式
	Type string `json:"type,omitempty"`
	// Icon 圖片網址
	Icon string `json:"icon,omitempty"`
}
