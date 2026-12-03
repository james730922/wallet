package query

type FileImageUploadReq struct {
	// Path 上傳路徑
	Path string `json:"path"`
	// FileName 圖片名稱
	FileName string `json:"file_name"`
	// Image 圖片檔案
	Image []byte `json:"image,omitempty"`
}
