package enums

type RegistrationMode int32

const (
	// RegistrationModeManualEnterInviteCode 人工輸入邀請碼
	RegistrationModeManualEnterInviteCode RegistrationMode = 0
	// RegistrationModeAutoFillInviteCode 自動帶入邀請碼
	RegistrationModeAutoFillInviteCode RegistrationMode = 1
)
