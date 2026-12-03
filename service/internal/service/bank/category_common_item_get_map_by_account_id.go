package bank

import (
	"context"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/cache"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
)

func newCategoryCommonItemGetMapByAccountID() *categoryCommonItemGetMapByAccountID {
	return &categoryCommonItemGetMapByAccountID{}
}

type categoryCommonItemGetMapByAccountID struct {
}

func (c *categoryCommonItemGetMapByAccountID) Handler(ctx context.Context) (map[int64]*entity.BankDepositCategoryItem, error) {
	items, err := c.get(ctx)
	if err != nil {
		logger.ApLog().Error(err)
		return nil, err
	}

	result := c.toMap(items)

	return result, err
}

func (c *categoryCommonItemGetMapByAccountID) get(ctx context.Context) ([]*entity.BankDepositCategoryItem, error) {
	result, ok := c.checkCategoryCache(cache.KeyBankDepositCategoryItem)
	if !ok {
		items, err := repositories.Category.GetItems(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx))
		if err != nil {
			return nil, err
		}
		result = items
		cache.Cache().Set(cache.KeyBankDepositCategoryItem, result, 0)
	}

	return result, nil
}

func (c *categoryCommonItemGetMapByAccountID) checkCategoryCache(key string) ([]*entity.BankDepositCategoryItem, bool) {
	data, ok := cache.Cache().Get(key)
	if !ok {
		return nil, ok
	}
	result := data.([]*entity.BankDepositCategoryItem)
	return result, ok
}

func (c *categoryCommonItemGetMapByAccountID) toMap(items []*entity.BankDepositCategoryItem) map[int64]*entity.BankDepositCategoryItem {
	result := make(map[int64]*entity.BankDepositCategoryItem, len(items))
	for _, item := range items {
		result[item.AccountID] = item
	}
	return result
}
