package controller

import (
	"github.com/gin-gonic/gin"

	"github.com/james730922/wallet/service/internal/controller/handler"
	"github.com/james730922/wallet/service/internal/dto/request"
	"github.com/james730922/wallet/service/internal/service/scanpaymember"
	"github.com/james730922/wallet/service/internal/utils/ctxs"
)

func newScanPayController(core scanpaymember.IMember) IScanPayController {
	return &scanPayController{
		core: core,
	}
}

type IScanPayController interface {
	Scan(ctx *gin.Context)
	Pay(ctx *gin.Context)
	QRCode(ctx *gin.Context)
}

type scanPayController struct {
	core scanpaymember.IMember
}

func (ac *scanPayController) Scan(ctx *gin.Context) {
	var req request.ScanPayScanRequest
	if !handler.BindRequest(ctx, &req) {
		return
	}

	resp, err := ac.core.Scan(ctxs.GetSelfContext(ctx), &req)
	handler.WriteResult(ctx, resp, err)
}

func (ac *scanPayController) Pay(ctx *gin.Context) {
	var req request.ScanPayAddPayRequest
	if !handler.BindRequest(ctx, &req) {
		return
	}

	resp, err := ac.core.Pay(ctxs.GetSelfContext(ctx), &req)
	handler.WriteResult(ctx, resp, err)
}

func (ac *scanPayController) QRCode(ctx *gin.Context) {
	var req request.ScanPayScanRequest
	if !handler.BindRequest(ctx, &req) {
		return
	}

	resp, err := ac.core.UploadQRCode(ctxs.GetSelfContext(ctx), &req)
	handler.WriteResult(ctx, resp, err)
}
