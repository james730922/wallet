package controller

import (
	"github.com/gin-gonic/gin"

	"github.com/james730922/wallet/service/internal/controller/handler"
	"github.com/james730922/wallet/service/internal/dto/request"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/service/auth"
	"github.com/james730922/wallet/service/internal/utils/ctxs"
)

func newAuthLoginController(core auth.ILoginMember) IAuthLogin {
	return &authLoginController{
		core: core,
	}
}

// IAuthLogin 定義會員登入與密碼管理的 HTTP API。
type IAuthLogin interface {
	// IdentifierLogout 登出。
	IdentifierLogout(ctx *gin.Context)
	// Registration 註冊會員。
	Registration(ctx *gin.Context)
	// LoginWithPasswd 密碼登錄。
	LoginWithPasswd(ctx *gin.Context)
	// UpdatePasswd 更新密碼。
	UpdatePasswd(ctx *gin.Context)
	// FirstUseSecurityPasswd 是否首次使用安全密碼。
	FirstUseSecurityPasswd(ctx *gin.Context)
	// ForgetSecurityPasswd 忘記安全密碼。
	ForgetSecurityPasswd(ctx *gin.Context)
	// UpdateSecurityPasswd 更新安全密碼。
	UpdateSecurityPasswd(ctx *gin.Context)
	// SecurityPasswdIdentifier 安全密碼認證，取得安全碼 Token。
	SecurityPasswdIdentifier(ctx *gin.Context)
}

type authLoginController struct {
	core auth.ILoginMember
}

func (ly *authLoginController) IdentifierLogout(ctx *gin.Context) {
	resp, err := ly.core.IdentifierLogout(ctxs.GetSelfContext(ctx))
	if err != nil {
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	if err := handler.Ctx.ResponseJSONStatusOK(ctx, resp); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
	}
}

func (ly *authLoginController) Registration(ctx *gin.Context) {
	var req request.RegistrationRequest

	if err := handler.Ctx.BindJSON(ctx, &req); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	resp, err := ly.core.Registration(ctxs.GetSelfContext(ctx), &req)
	if err != nil {
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	if err := handler.Ctx.ResponseJSONStatusOK(ctx, resp); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
	}
}

func (ly *authLoginController) LoginWithPasswd(ctx *gin.Context) {
	var req request.LoginRequest

	if err := handler.Ctx.BindJSON(ctx, &req); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	resp, err := ly.core.LoginWithPasswd(ctxs.GetSelfContext(ctx), &req)
	if err != nil {
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	if err := handler.Ctx.ResponseJSONStatusOK(ctx, resp); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
	}
}

func (ly *authLoginController) UpdatePasswd(ctx *gin.Context) {
	var req request.LoginUpdatePasswdRequest

	if err := handler.Ctx.BindJSON(ctx, &req); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	resp, err := ly.core.UpdatePasswd(ctxs.GetSelfContext(ctx), &req)
	if err != nil {
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	if err := handler.Ctx.ResponseJSONStatusOK(ctx, resp); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
	}
}

func (ly *authLoginController) FirstUseSecurityPasswd(ctx *gin.Context) {
	resp, err := ly.core.FirstUseSecurityPasswd(ctxs.GetSelfContext(ctx))
	if err != nil {
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	if err := handler.Ctx.ResponseJSONStatusOK(ctx, resp); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
	}
}

func (ly *authLoginController) ForgetSecurityPasswd(ctx *gin.Context) {
	var req request.SecurityPasswdForgetRequest

	if err := handler.Ctx.BindJSON(ctx, &req); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	resp, err := ly.core.ForgetSecurityPasswd(ctxs.GetSelfContext(ctx), &req)
	if err != nil {
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	if err := handler.Ctx.ResponseJSONStatusOK(ctx, resp); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
	}
}

func (ly *authLoginController) UpdateSecurityPasswd(ctx *gin.Context) {
	var req request.SecurityPasswdUpdateRequest

	if err := handler.Ctx.BindJSON(ctx, &req); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	resp, err := ly.core.UpdateSecurityPasswd(ctxs.GetSelfContext(ctx), &req)
	if err != nil {
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	if err := handler.Ctx.ResponseJSONStatusOK(ctx, resp); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
	}
}

func (ly *authLoginController) SecurityPasswdIdentifier(ctx *gin.Context) {
	var req request.SecurityPasswdIdentifierRequest

	if err := handler.Ctx.BindJSON(ctx, &req); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	resp, err := ly.core.SecurityIdentifier(ctxs.GetSelfContext(ctx), &req)
	if err != nil {
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	if err := handler.Ctx.ResponseJSONStatusOK(ctx, resp); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
	}
}
