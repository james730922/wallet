package deposit

import (
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newDepositConfigRepository() DepositConfigRepository {
	return &depositConfigRepository{}
}

type DepositConfigRepository interface {
	First(dc *gorm.DB) (*entity.DepositConfig, error)
}

type depositConfigRepository struct{}

func (dao *depositConfigRepository) First(dc *gorm.DB) (*entity.DepositConfig, error) {
	result := entity.DepositConfig{}

	if err := dc.First(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return &result, nil
}
