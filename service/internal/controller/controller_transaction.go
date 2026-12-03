package controller

import (
	"github.com/gin-gonic/gin"

	"github.com/james730922/wallet/service/internal/controller/handler"
	"github.com/james730922/wallet/service/internal/dto/request"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/service/transactionmember"
	"github.com/james730922/wallet/service/internal/utils/ctxs"
)

func newTransactionController(core transactionmember.IMember) ITransactionController {
	return &transactionController{
		core: core,
	}
}

type ITransactionController interface {
	List(ctx *gin.Context)
	Detail(ctx *gin.Context)
}

type transactionController struct {
	core transactionmember.IMember
}

func (mc *transactionController) List(ctx *gin.Context) {
	var req request.TransactionRequest
	if err := handler.Ctx.BindJSON(ctx, &req); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	resp, err := mc.core.List(ctxs.GetSelfContext(ctx), &req)
	if err != nil {
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	if err := handler.Ctx.ResponseJSONStatusOK(ctx, resp); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
	}
}

func (mc *transactionController) Detail(ctx *gin.Context) {
	id, err := handler.Ctx.GetParamInt64(ctx, "id")
	if err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	resp, err := mc.core.Detail(ctxs.GetSelfContext(ctx), id)
	if err != nil {
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	if err := handler.Ctx.ResponseJSONStatusOK(ctx, resp); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
	}
}
