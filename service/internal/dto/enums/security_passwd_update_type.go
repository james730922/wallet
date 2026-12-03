package enums

type SecurityPasswdUpdateType int32

const (
	// SecurityPasswdUpdateTypeFirstToAdd 首次新增密碼
	SecurityPasswdUpdateTypeFirstToAdd SecurityPasswdUpdateType = 0
	// SecurityPasswdUpdateTypeUpdatePwd 驗證成功更新密碼
	SecurityPasswdUpdateTypeUpdatePwd SecurityPasswdUpdateType = 1
	// SecurityPasswdUpdateTypeForgetToUpdate 忘記密碼更新
	SecurityPasswdUpdateTypeForgetToUpdate SecurityPasswdUpdateType = 2
)
