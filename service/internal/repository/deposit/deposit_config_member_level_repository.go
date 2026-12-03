package deposit

import (
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/db"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newDepositConfigMemberLevelRepository() DepositConfigMemberLevelRepository {
	return &depositConfigMemberLevelRepository{}
}

type DepositConfigMemberLevelRepository interface {
	First(dc *gorm.DB, memberLevel int64) (*entity.DepositConfigMemberLevel, error)
	List(dc *gorm.DB, cond *query.DepositConfigMemberLevelQuery) ([]*entity.DepositConfigMemberLevel, error)
}

type depositConfigMemberLevelRepository struct {
}

func (dao *depositConfigMemberLevelRepository) First(dc *gorm.DB, memberLevel int64) (*entity.DepositConfigMemberLevel, error) {
	result := entity.DepositConfigMemberLevel{}

	err := dc.
		Where("member_level = ?", memberLevel).
		First(&result).Error
	if err != nil {
		return nil, errs.ConvertDB(err)
	}

	return &result, nil
}

func (dao *depositConfigMemberLevelRepository) List(dc *gorm.DB, cond *query.DepositConfigMemberLevelQuery) ([]*entity.DepositConfigMemberLevel, error) {
	iQuery := query.NewQuery(cond)
	result := make([]*entity.DepositConfigMemberLevel, 0, iQuery.Paging().Size)

	if err := dc.
		Scopes(db.ParseWhere(iQuery.Where())).
		Scopes(db.ParsePaging(iQuery.Paging())).Find(&result).
		Error; err != nil {
		return nil, errs.ConvertDB(err)
	}
	return result, nil
}
