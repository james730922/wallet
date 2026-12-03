package deposit

import (
	"context"
	"sync"

	"github.com/james730922/wallet/service/internal/utils/pointer"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newDepositCategory() *depositCategory {
	return &depositCategory{}
}

type depositCategory struct {
	mx sync.Mutex
}

func (de *depositCategory) Handler(ctx context.Context) (map[int64]string, error) {
	cond := &query.BankDepositCategoryItemViewCond{
		AccountStatus:  pointer.To(int(entity.BankAccountStatusEnable)),
		CategoryStatus: pointer.To(int(entity.DepositCategoryStatusEnable)),
	}
	items, err := self.DepositCommon.CategoryItem(ctx, cond)
	if err != nil {
		return nil, errs.CommonNoData
	}

	result := make(map[int64]string)
	for _, v := range items {
		result[v.AccountID] = v.CategoryName
	}
	return result, nil
}
