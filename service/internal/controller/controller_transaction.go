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
	if !handler.BindRequest(ctx, &req) {
		return
	}

	resp, err := mc.core.List(ctxs.GetSelfContext(ctx), &req)
	handler.WriteResult(ctx, resp, err)
}

func (mc *transactionController) Detail(ctx *gin.Context) {
	id, err := handler.Ctx.GetParamInt64(ctx, "id")
	if err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	resp, err := mc.core.Detail(ctxs.GetSelfContext(ctx), id)
	handler.WriteResult(ctx, resp, err)
}
