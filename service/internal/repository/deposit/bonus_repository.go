package deposit

import (
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/db"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newBonusRepository() BonusRepository {
	return &bonusRepository{}
}

type BonusRepository interface {
	First(dc *gorm.DB, cond *query.OrderBonusQuery) (*entity.OrderBonus, error)
	List(dc *gorm.DB, cond *query.OrderBonusQuery) ([]*entity.OrderBonus, error)
}

func (dao *bonusRepository) List(dc *gorm.DB, cond *query.OrderBonusQuery) ([]*entity.OrderBonus, error) {
	query := query.NewQuery(cond)
	result := make([]*entity.OrderBonus, 0)

	if err := dc.
		Scopes(db.ParseWhere(query.Where())).
		Find(&result).
		Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return result, nil
}

type bonusRepository struct {
	entity.OrderBonus
}

func (dao *bonusRepository) First(dc *gorm.DB, cond *query.OrderBonusQuery) (*entity.OrderBonus, error) {
	query := query.NewQuery(cond)
	var result entity.OrderBonus

	if err := dc.
		Scopes(db.ParseWhere(query.Where())).
		First(&result).
		Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return &result, nil
}
