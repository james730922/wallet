package wallet

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newWalletRepository() WalletRepository {
	return &walletRepository{}
}

type WalletRepository interface {
	First(dc *gorm.DB, memberID int64) (*entity.WalletMember, error)
	FirstForUpdate(dc *gorm.DB, memberID int64) (*entity.WalletMember, error)
	Insert(dc *gorm.DB, cond *entity.WalletMember) error
	Update(dc *gorm.DB, cond query.IUpdate) error
}

type walletRepository struct{}

func (dao *walletRepository) First(dc *gorm.DB, memberID int64) (*entity.WalletMember, error) {
	var result entity.WalletMember

	if err := dc.Where("member_id = ?", memberID).
		First(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return &result, nil
}

func (dao *walletRepository) FirstForUpdate(dc *gorm.DB, memberID int64) (*entity.WalletMember, error) {
	var result entity.WalletMember

	if err := dc.
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("member_id = ?", memberID).
		First(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return &result, nil
}

func (dao *walletRepository) Insert(dc *gorm.DB, cond *entity.WalletMember) error {
	if err := dc.Create(cond).Error; err != nil {
		return err
	}

	return nil
}

func (dao *walletRepository) Update(dc *gorm.DB, cond query.IUpdate) error {
	result := dc.Model(&entity.WalletMember{}).
		Where(cond.Where()).Updates(cond.Update())
	if result.Error != nil {
		return errs.ConvertDB(result.Error)
	}
	if result.RowsAffected != 1 {
		return errs.DBUpdateZeroRow
	}
	return nil
}
