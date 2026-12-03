package bank

import (
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newCategoryRepository() CategoryRepository {
	return &categoryRepository{}

}

type CategoryRepository interface {
	List(dc *gorm.DB) ([]*entity.DepositCategory, error)
	GetItems(dc *gorm.DB) ([]*entity.BankDepositCategoryItem, error)
	ListType(dc *gorm.DB) ([]*entity.BankDepositCategoryType, error)
}

type categoryRepository struct{}

func (dao *categoryRepository) List(dc *gorm.DB) ([]*entity.DepositCategory, error) {
	var result []*entity.DepositCategory

	if err := dc.Order("sort").
		Find(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return result, nil
}

func (dao *categoryRepository) GetItems(dc *gorm.DB) ([]*entity.BankDepositCategoryItem, error) {
	var result []*entity.BankDepositCategoryItem

	if err := dc.Find(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return result, nil
}

func (dao *categoryRepository) ListType(dc *gorm.DB) ([]*entity.BankDepositCategoryType, error) {
	var result []*entity.BankDepositCategoryType

	if err := dc.Find(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return result, nil
}
