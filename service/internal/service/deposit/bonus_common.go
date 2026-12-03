package deposit

import (
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/repository/query"
)

func newBonusCommon() IBonusCommon {
	return &bonusCommonUseCase{}
}

type IBonusCommon interface {
	SelectDepositBonus(dc *gorm.DB, cond *query.OrderBonusQuery) (*entity.OrderBonus, error)
	ListDepositBonus(dc *gorm.DB, cond *query.OrderBonusQuery) ([]*entity.OrderBonus, error)
}

type bonusCommonUseCase struct{}

func (uc *bonusCommonUseCase) SelectDepositBonus(dc *gorm.DB, cond *query.OrderBonusQuery) (*entity.OrderBonus, error) {
	return repositories.Bonus.First(dc, cond)
}

func (uc *bonusCommonUseCase) ListDepositBonus(dc *gorm.DB, cond *query.OrderBonusQuery) ([]*entity.OrderBonus, error) {
	return repositories.Bonus.List(dc, cond)
}
