package config

type LogHandler struct{}

// GetSysLog 系統log
func (LogHandler) GetSysLog() string {
	return zqbConf.v.GetString("log.sys_log")
}

// GetApLog 服務log
func (LogHandler) GetApLog() string {
	return zqbConf.v.GetString("log.ap_log")
}

// GetAccessLog 訪問log
func (LogHandler) GetAccessLog() string {
	return zqbConf.v.GetString("log.access_log")
}

// GetGinLogEnable Gin log 啟用狀態
func (LogHandler) GetGinLogEnable() bool {
	return zqbConf.v.GetBool("log.gin_log_enable")
}
