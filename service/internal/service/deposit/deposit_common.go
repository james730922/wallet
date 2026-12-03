package deposit

import (
	"context"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/repository/query"
)

func newDepositCommon() IDepositCommon {
	return &depositCommonUseCase{
		categoryItem: newDepositCommonCategoryItem(),
	}
}

type IDepositCommon interface {
	Order(ctx context.Context, cond *entity.Deposit) (int64, error)
	CategoryItem(ctx context.Context, cond *query.BankDepositCategoryItemViewCond) ([]*entity.BankDepositCategoryItemView, error)
	GetAccount(ctx context.Context, cond *query.BankAccountQuery) (*entity.BankAccount, error)
}

type depositCommonUseCase struct {
	order        *depositCommonOrder
	categoryItem *depositCommonCategoryItem
}

// Order 會員入款
func (de *depositCommonUseCase) Order(ctx context.Context, cond *entity.Deposit) (int64, error) {
	return de.order.Handler(ctx, cond)
}

func (de *depositCommonUseCase) CategoryItem(ctx context.Context, cond *query.BankDepositCategoryItemViewCond) ([]*entity.BankDepositCategoryItemView, error) {
	return de.categoryItem.Handler(ctx, cond)
}

func (de *depositCommonUseCase) GetAccount(ctx context.Context, cond *query.BankAccountQuery) (*entity.BankAccount, error) {
	return repositories.Account.First(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx), query.NewQuery(cond))
}
