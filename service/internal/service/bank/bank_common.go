package bank

import (
	"context"

	"github.com/james730922/wallet/service/internal/utils/pointer"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newBankCommon() IBankCommon {
	bankCommon := &bankCommonUseCase{
		_map: newBankCommonList(),
	}
	return bankCommon
}

type IBankCommon interface {
	GetByCode(ctx context.Context, code string) *entity.BankCode
	First(ctx context.Context, cond *query.BankCodeQuery) (*entity.BankCode, error)
	List(ctx context.Context, cond *query.BankCodeQuery) ([]*entity.BankCode, error)
	Map(ctx context.Context, cond *query.BankCodeQuery) (map[string]*entity.BankCode, error)
}

type bankCommonUseCase struct {
	_map *bankCommonList
}

func (b *bankCommonUseCase) GetByCode(ctx context.Context, code string) *entity.BankCode {
	data, err := b.List(ctx, &query.BankCodeQuery{Code: pointer.To(code)})
	if err != nil {
		return nil
	}
	if len(data) == 0 {
		return nil
	}

	return data[0]
}

func (b *bankCommonUseCase) First(ctx context.Context, cond *query.BankCodeQuery) (*entity.BankCode, error) {
	data, err := b.List(ctx, cond)
	if err != nil {
		return nil, err
	}

	if len(data) != 1 {
		return nil, errs.CommonNoData
	}

	return data[0], nil
}

func (b *bankCommonUseCase) List(ctx context.Context, cond *query.BankCodeQuery) ([]*entity.BankCode, error) {
	return b._map.Handler(ctx, cond)
}

func (b *bankCommonUseCase) Map(ctx context.Context, cond *query.BankCodeQuery) (map[string]*entity.BankCode, error) {
	data, err := b.List(ctx, cond)
	if err != nil {
		return nil, err
	}

	res := make(map[string]*entity.BankCode, len(data))
	for _, v := range data {
		res[v.Code] = v
	}

	return res, nil
}
