package auth

import (
	"context"

	"github.com/james730922/wallet/service/internal/dto/request"
	"github.com/james730922/wallet/service/internal/dto/response"
)

func newLoginMember() ILoginMember {
	return &loginMemberUseCase{
		logout:                   newLoginMemberLogout(),
		regist:                   newLoginMemberRegistration(),
		login:                    newLoginMemberWithPasswd(),
		updatePasswd:             newUpdatePasswd(),
		firstUseScanPay:          newSecurityPasswdFirstUse(),
		forgetScanPayPasswd:      newSecurityPasswdForget(),
		securityPasswdIdentifier: newSecurityPasswdIdentifier(),
		updateScanPayPasswd:      newSecurityPasswdUpdate(),
	}
}

type ILoginMember interface {
	// IdentifierLogout 登出
	IdentifierLogout(ctx context.Context) (*response.LogoutResponse, error)
	// Registration 註冊
	Registration(ctx context.Context, req *request.RegistrationRequest) (*response.RegistrationResponse, error)
	// LoginWithPasswd 以密碼登錄
	LoginWithPasswd(ctx context.Context, req *request.LoginRequest) (*response.LoginResponse, error)
	// UpdatePasswd 更新密碼
	UpdatePasswd(ctx context.Context, req *request.LoginUpdatePasswdRequest) (*response.LoginUpdatePasswdResponse, error)
	// FirstUseSecurityPasswd 驗證使否首次安全密碼
	FirstUseSecurityPasswd(ctx context.Context) (*response.SecurityPasswdFirstUseResponse, error)
	// ForgetSecurityPasswd 忘記安全密碼
	ForgetSecurityPasswd(ctx context.Context, req *request.SecurityPasswdForgetRequest) (*response.SecurityPasswdForgetResponse, error)
	// UpdateSecurityPasswd 更新安全密碼
	UpdateSecurityPasswd(ctx context.Context, req *request.SecurityPasswdUpdateRequest) (*response.SecurityPasswdUpdateResponse, error)
	// SecurityIdentifier 安全密碼認證，取得安全碼 Token
	SecurityIdentifier(ctx context.Context, req *request.SecurityPasswdIdentifierRequest) (*response.SecurityPasswdIdentifierResponse, error)
	// 滑動驗證註冊
}

// 會員登入
type loginMemberUseCase struct {
	logout                   *loginMemberLogout
	regist                   *loginMemberRegistration
	login                    *loginMemberWithPasswd
	updatePasswd             *updatePasswd
	firstUseScanPay          *securityPasswdFirstUse
	forgetScanPayPasswd      *securityPasswdForget
	securityPasswdIdentifier *securityPasswdIdentifier
	updateScanPayPasswd      *securityPasswdUpdate
}

// IdentifierLogout 登出
func (lg *loginMemberUseCase) IdentifierLogout(ctx context.Context) (*response.LogoutResponse, error) {
	return lg.logout.Handler(ctx)
}

// Registration 註冊
func (lg *loginMemberUseCase) Registration(ctx context.Context, req *request.RegistrationRequest) (*response.RegistrationResponse, error) {
	return lg.regist.Handler(ctx, req)
}

func (lg *loginMemberUseCase) LoginWithPasswd(ctx context.Context, req *request.LoginRequest) (*response.LoginResponse, error) {
	return lg.login.Handler(ctx, req)
}

func (lg *loginMemberUseCase) UpdatePasswd(ctx context.Context, req *request.LoginUpdatePasswdRequest) (*response.LoginUpdatePasswdResponse, error) {
	return lg.updatePasswd.Handler(ctx, req)
}

func (lg *loginMemberUseCase) FirstUseSecurityPasswd(ctx context.Context) (*response.SecurityPasswdFirstUseResponse, error) {
	return lg.firstUseScanPay.Handler(ctx)
}

func (lg *loginMemberUseCase) ForgetSecurityPasswd(ctx context.Context, req *request.SecurityPasswdForgetRequest) (*response.SecurityPasswdForgetResponse, error) {
	return lg.forgetScanPayPasswd.Handler(ctx, req)
}

func (lg *loginMemberUseCase) UpdateSecurityPasswd(ctx context.Context, req *request.SecurityPasswdUpdateRequest) (*response.SecurityPasswdUpdateResponse, error) {
	return lg.updateScanPayPasswd.Handler(ctx, req)
}

func (lg *loginMemberUseCase) SecurityIdentifier(ctx context.Context, req *request.SecurityPasswdIdentifierRequest) (*response.SecurityPasswdIdentifierResponse, error) {
	return lg.securityPasswdIdentifier.Handler(ctx, req)
}
