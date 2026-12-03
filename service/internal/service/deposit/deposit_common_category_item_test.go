package deposit

import (
	"testing"

	"github.com/james730922/wallet/service/internal/utils/pointer"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/repository/query"
)

func TestDepositCategoryItemFilterUsesCategoryStatus(t *testing.T) {
	items := []*entity.BankDepositCategoryItemView{
		{CategoryID: 1, AccountStatus: 1, CategoryStatus: 0},
		{CategoryID: 2, AccountStatus: 0, CategoryStatus: 1},
	}

	got := newDepositCommonCategoryItem().filter(items, &query.BankDepositCategoryItemViewCond{
		AccountStatus:  pointer.To(0),
		CategoryStatus: pointer.To(1),
	})

	if len(got) != 1 || got[0].CategoryID != 2 {
		t.Fatalf("filter() = %#v, want category 2", got)
	}
}
