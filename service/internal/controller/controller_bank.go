package controller

import (
	"github.com/gin-gonic/gin"

	"github.com/james730922/wallet/service/internal/controller/handler"
	"github.com/james730922/wallet/service/internal/dto/response"
	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/service/bank"
)

func newBankController(core bank.IBankCommon) IBankController {
	return &bankController{
		core: core,
	}
}

type IBankController interface {
	List(ctx *gin.Context)
}

type bankController struct {
	core bank.IBankCommon
}

func (bk *bankController) List(ctx *gin.Context) {
	banks, err := bk.core.List(ctx, &query.BankCodeQuery{})
	if err != nil {
		handler.Ctx.ResponseJSONError(ctx, err)
		return
	}

	resp := bk.arrangeResp(banks)

	if err := handler.Ctx.ResponseJSONStatusOK(ctx, resp); err != nil {
		logger.ApLog().Error(err)
		handler.Ctx.ResponseJSONError(ctx, err)
	}
}

func (bk *bankController) arrangeResp(banks []*entity.BankCode) *response.BankListResponse {
	data := []*response.BankListItem{}

	for _, v := range banks {
		data = append(data, &response.BankListItem{
			Code:  v.Code,
			Name:  v.Name,
			Image: v.Image,
		})
	}

	return &response.BankListResponse{Data: data}

}
