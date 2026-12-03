package enums

type RegistrationMode int32

const (
	// 人工輸入邀請碼
	RegistrationModeManualEnterInviteCode RegistrationMode = 0
	// 自動帶入邀請碼
	RegistrationModeAutoFillInviteCode RegistrationMode = 1
)
