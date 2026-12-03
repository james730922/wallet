package transactionmember

import (
	"context"

	"github.com/james730922/wallet/service/internal/dto/request"
	"github.com/james730922/wallet/service/internal/dto/response"
)

func newMember() *memberUseCase {
	return &memberUseCase{}
}

type IMember interface {
	List(ctx context.Context, req *request.TransactionRequest) (*response.TransactionListResponse, error)
	Detail(ctx context.Context, id int64) (*response.TransactionDetailResponse, error)
}

type memberUseCase struct {
	list   *memberList
	detail *memberDetail
}

func (uc *memberUseCase) List(ctx context.Context, req *request.TransactionRequest) (*response.TransactionListResponse, error) {
	return uc.list.Handler(ctx, req)
}

func (uc *memberUseCase) Detail(ctx context.Context, id int64) (*response.TransactionDetailResponse, error) {
	return uc.detail.Handler(ctx, id)
}
