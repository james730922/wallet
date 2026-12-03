package deposit

import (
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newDepositConfigMemberRepository() DepositConfigMemberRepository {
	return &depositConfigMemberRepository{}
}

type DepositConfigMemberRepository interface {
	First(dc *gorm.DB, memberID int64) (*entity.DepositConfigMember, error)
}

type depositConfigMemberRepository struct {
}

func (dao *depositConfigMemberRepository) First(dc *gorm.DB, memberID int64) (*entity.DepositConfigMember, error) {
	result := entity.DepositConfigMember{}

	err := dc.
		Where("member_id = ?", memberID).
		First(&result).Error
	if err != nil {
		return nil, errs.ConvertDB(err)
	}

	return &result, nil
}
