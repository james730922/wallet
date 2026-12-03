package bank

import (
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newBankRepository() BankRepository {
	return &bankRepository{}
}

type BankRepository interface {
	List(dc *gorm.DB) ([]*entity.BankCode, error)
}

type bankRepository struct {
	entity.BankCode
}

func (dao *bankRepository) List(dc *gorm.DB) ([]*entity.BankCode, error) {
	var result []*entity.BankCode

	if err := dc.Order("code").
		Find(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return result, nil
}
