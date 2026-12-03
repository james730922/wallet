package bank

import (
	"context"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/cache"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newCategoryCommonTypeGet() *categoryCommonTypeGet {
	return &categoryCommonTypeGet{}
}

type categoryCommonTypeGet struct {
}

func (c *categoryCommonTypeGet) Handler(ctx context.Context) ([]*entity.BankDepositCategoryType, error) {
	result, ok := c.getCache(cache.KeyBankDepositCategoryType)
	if !ok {
		newData, err := c.get()
		if err != nil {
			logger.ApLog().Error(err)
			return nil, err
		}

		result = newData
	}

	return result, nil
}

func (c *categoryCommonTypeGet) get() ([]*entity.BankDepositCategoryType, error) {
	if result, ok := c.getCache(cache.KeyBankDepositCategoryType); ok {
		return result, nil
	}

	result, err := repositories.Category.ListType(packet.DB.Session(&gorm.Session{NewDB: true}))
	if err != nil {
		logger.ApLog().Error(err)
		return nil, errs.CommonNoData
	}
	cache.Cache().Set(cache.KeyBankDepositCategoryType, result, 0)

	return result, nil
}

func (c *categoryCommonTypeGet) getCache(key string) ([]*entity.BankDepositCategoryType, bool) {
	data, ok := cache.Cache().Get(key)
	if !ok {
		return nil, ok
	}
	result := data.([]*entity.BankDepositCategoryType)
	return result, ok
}
