package deposit

import (
	"context"
	"gorm.io/gorm"
	"strconv"
	"strings"
	"sync"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/cache"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newDepositCommonCategoryItem() *depositCommonCategoryItem {
	return &depositCommonCategoryItem{}
}

type depositCommonCategoryItem struct {
	mx sync.Mutex
}

func (de *depositCommonCategoryItem) Handler(ctx context.Context, cond *query.BankDepositCategoryItemViewCond) ([]*entity.BankDepositCategoryItemView, error) {
	data, ok := de.checkCache(cache.KeyBankDepositCategoryItemForMember)
	if !ok {
		category, err := de.fetch(ctx)
		if err != nil {
			logger.ApLog().Error(err)
			return nil, err
		}
		data = category
	}
	result := de.filter(data, cond)

	return result, nil
}

func (de *depositCommonCategoryItem) fetch(ctx context.Context) ([]*entity.BankDepositCategoryItemView, error) {
	categorieItems, err := repositories.Member.SelectCategoryItem(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx))
	if err != nil {
		logger.ApLog().Error(err)
		return nil, errs.CommonNoData
	}
	cache.Cache().Set(cache.KeyBankDepositCategoryItemForMember, categorieItems, 0)

	return categorieItems, nil
}

func (de *depositCommonCategoryItem) checkCache(key string) ([]*entity.BankDepositCategoryItemView, bool) {
	data, ok := cache.Cache().Get(key)
	if !ok {
		return nil, ok
	}
	result := data.([]*entity.BankDepositCategoryItemView)
	return result, ok
}

func (de *depositCommonCategoryItem) filter(items []*entity.BankDepositCategoryItemView, cond *query.BankDepositCategoryItemViewCond) []*entity.BankDepositCategoryItemView {
	var res []*entity.BankDepositCategoryItemView
	for _, item := range items {
		if cond.AccountStatus != nil && item.AccountStatus != *cond.AccountStatus {
			continue
		}
		if cond.AccountVisible != nil && item.AccountVisible != *cond.AccountVisible {
			continue
		}
		if cond.CategoryStatus != nil && item.CategoryStatus != *cond.CategoryStatus {
			continue
		}
		if cond.MemberLevel != nil && *cond.MemberLevel != entity.BankAccountAllLevels.Int() {
			allowed := false
			for _, level := range strings.Split(strings.Trim(item.Levels, ","), ",") {
				if level == strconv.Itoa(*cond.MemberLevel) || level == strconv.Itoa(entity.BankAccountAllLevels.Int()) {
					allowed = true
					break
				}
			}
			if !allowed {
				continue
			}
		}
		res = append(res, item)
	}
	return res
}
