package bank

import (
	"context"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/cache"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/repository/query"
)

func newBankCommonList() *bankCommonList {
	return &bankCommonList{}
}

type bankCommonList struct {
}

func (b *bankCommonList) Handler(ctx context.Context, cond *query.BankCodeQuery) ([]*entity.BankCode, error) {
	data, ok := b.checkCache(cache.KeyBankCode)
	if !ok {
		bankCode, err := b.fetch(ctx)
		if err != nil {
			return nil, err
		}
		data = bankCode
	}
	result := b.filter(data, cond)

	return result, nil
}

func (b *bankCommonList) fetch(ctx context.Context) ([]*entity.BankCode, error) {
	result, ok := b.checkCache(cache.KeyBankCode)
	if !ok {
		bankCode, err := b.getBankCode(ctx)
		if err != nil {
			logger.ApLog().Error(err)
			return nil, err
		}
		cache.Cache().Set(cache.KeyBankCode, bankCode, 0)
		result = bankCode
	}

	return result, nil
}

func (b *bankCommonList) checkCache(key string) ([]*entity.BankCode, bool) {
	data, ok := cache.Cache().Get(key)
	if !ok {
		return nil, ok
	}
	result := data.([]*entity.BankCode)
	return result, ok
}

func (b *bankCommonList) getBankCode(ctx context.Context) ([]*entity.BankCode, error) {
	result, err := repositories.Bank.List(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx))
	if err != nil {
		logger.ApLog().Errorf("select bank code err: %v", err)
		return nil, err
	}

	return result, nil
}

func (b *bankCommonList) filter(banks []*entity.BankCode, cond *query.BankCodeQuery) []*entity.BankCode {
	res := []*entity.BankCode{}
	for _, bank := range banks {
		if cond.Code != nil && bank.Code != *cond.Code {
			continue
		}
		if cond.Status != nil && int(bank.Status) != *cond.Status {
			continue
		}
		if cond.BankName != nil && bank.Name != *cond.BankName {
			continue
		}
		res = append(res, bank)
	}
	return res
}
