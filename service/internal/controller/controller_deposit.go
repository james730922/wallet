package controller

import (
	"github.com/gin-gonic/gin"

	"github.com/james730922/wallet/service/internal/controller/handler"
	"github.com/james730922/wallet/service/internal/dto/request"
	"github.com/james730922/wallet/service/internal/service/deposit"
	"github.com/james730922/wallet/service/internal/utils/ctxs"
)

func newDepositController(core deposit.IDepositMember) IDepositController {
	return &depositController{
		core: core,
	}
}

type IDepositController interface {
	List(ctx *gin.Context)
	Methods(ctx *gin.Context)
	Order(ctx *gin.Context)
}

type depositController struct {
	core deposit.IDepositMember
}

func (dy *depositController) List(ctx *gin.Context) {
	var req request.DepositListRequest
	if !handler.BindRequest(ctx, &req) {
		return
	}
	resp, err := dy.core.List(ctxs.GetSelfContext(ctx), &req)
	handler.WriteResult(ctx, resp, err)
}

func (dy *depositController) Methods(ctx *gin.Context) {
	resp, err := dy.core.Methods(ctxs.GetSelfContext(ctx))
	handler.WriteResult(ctx, resp, err)
}

func (dy *depositController) Order(ctx *gin.Context) {
	var req request.DepositOrderRequest
	if !handler.BindRequest(ctx, &req) {
		return
	}

	resp, err := dy.core.Order(ctxs.GetSelfContext(ctx), &req)
	handler.WriteResult(ctx, resp, err)
}
