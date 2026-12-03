package scanpay

import (
	"context"

	"github.com/james730922/wallet/service/internal/repository/query"
)

func newScanPayCommon() IScanPayCommon {
	return &scanPayCommonUseCase{}
}

type IScanPayCommon interface {
	CreateOrder(ctx context.Context, cond *query.OrderScanPayCreateCond) (int64, error)
	OrderPay(ctx context.Context, cond *query.OrderScanPayToPayCond) (int64, error)
}

type scanPayCommonUseCase struct {
	add *scanPayCommonOrder
	pay *scanPayCommonOrderPay
}

// CreateOrder 下單
func (uc *scanPayCommonUseCase) CreateOrder(ctx context.Context, cond *query.OrderScanPayCreateCond) (int64, error) {
	return uc.add.Handler(ctx, cond)
}

// OrderPay 付款
func (uc *scanPayCommonUseCase) OrderPay(ctx context.Context, cond *query.OrderScanPayToPayCond) (int64, error) {
	return uc.pay.Handler(ctx, cond)
}
