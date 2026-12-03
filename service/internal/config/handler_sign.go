package config

type SignHandler struct{}

// GetSalt 預設過期秒數
func (SignHandler) GetSalt() []byte {
	return []byte(zqbConf.v.GetString("sign.salt"))
}
