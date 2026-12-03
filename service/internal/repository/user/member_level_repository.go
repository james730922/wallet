package user

import (
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newMemberLevelRepository() MemberLevelRepository {
	return &memberLevelRepository{}
}

type MemberLevelRepository interface {
	// First 查找單一分級
	First(dc *gorm.DB, cond query.IQuery) (*entity.MemberLevel, error)
	// List 列出所有分級
	List(dc *gorm.DB) ([]*entity.MemberLevel, error)
	// Update 更新註冊時的會員層級人數
	Update(dc *gorm.DB, cond query.IUpdate) error
}

type memberLevelRepository struct{}

// First 查找單一分級
func (dao *memberLevelRepository) First(dc *gorm.DB, cond query.IQuery) (*entity.MemberLevel, error) {
	var result entity.MemberLevel

	if err := dc.Where(cond.Where()).First(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return &result, nil
}

// List 列出所有分級
func (dao *memberLevelRepository) List(dc *gorm.DB) ([]*entity.MemberLevel, error) {
	var result []*entity.MemberLevel

	if err := dc.Order("sort").
		Find(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return result, nil
}

// Update 更新註冊時的會員層級人數
func (dao *memberLevelRepository) Update(dc *gorm.DB, cond query.IUpdate) error {
	if err := dc.Model(entity.MemberLevel{}).
		Where(cond.Where()).
		Updates(cond.Update()).
		Error; err != nil {
		return err
	}

	return nil
}
