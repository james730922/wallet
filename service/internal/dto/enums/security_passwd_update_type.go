package enums

type SecurityPasswdUpdateType int32

const (
	// 首次新增密碼
	SecurityPasswdUpdateTypeFirstToAdd SecurityPasswdUpdateType = 0
	// 驗證成功更新密碼
	SecurityPasswdUpdateTypeUpdatePwd SecurityPasswdUpdateType = 1
	// 忘記密碼更新
	SecurityPasswdUpdateTypeForgetToUpdate SecurityPasswdUpdateType = 2
)
