package bank

import (
	"context"
	"gorm.io/gorm"
	"sort"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/cache"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newCategoryCommonGet() *categoryCommonGet {
	return &categoryCommonGet{}
}

type categoryCommonGet struct {
}

func (c *categoryCommonGet) Handler(ctx context.Context, cond *query.DepositCategoryQuery) ([]*entity.DepositCategory, error) {
	data, ok := c.getCache(cache.KeyBankDepositCategory)
	if !ok {
		newData, err := c.get()
		if err != nil {
			logger.ApLog().Error(err)
			return nil, err
		}

		data = newData
	}

	results := c.find(data, cond)

	return results, nil
}

func (c *categoryCommonGet) get() ([]*entity.DepositCategory, error) {
	if result, ok := c.getCache(cache.KeyBankDepositCategory); ok {
		return result, nil
	}

	result, err := repositories.Category.List(packet.DB.Session(&gorm.Session{NewDB: true}))
	if err != nil {
		logger.ApLog().Error(err)
		return nil, errs.CommonNoData
	}
	cache.Cache().Set(cache.KeyBankDepositCategory, result, 0)

	return result, nil
}

func (c *categoryCommonGet) getCache(key string) ([]*entity.DepositCategory, bool) {
	data, ok := cache.Cache().Get(key)
	if !ok {
		return nil, ok
	}
	result := data.([]*entity.DepositCategory)
	return result, ok
}

func (c *categoryCommonGet) find(items []*entity.DepositCategory, cond *query.DepositCategoryQuery) []*entity.DepositCategory {
	var res []*entity.DepositCategory
	for _, item := range items {
		if cond.ID != nil && item.ID != *cond.ID {
			continue
		}
		if cond.Name != nil && item.Name != *cond.Name {
			continue
		}
		res = append(res, item)
	}
	sort.SliceStable(res, func(i, j int) bool { return res[i].Sort < res[j].Sort })
	return res
}
