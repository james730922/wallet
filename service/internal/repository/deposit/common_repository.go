package deposit

import (
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/db"
	"github.com/james730922/wallet/service/internal/repository/query"
)

func newCommonRepository() CommonRepository {
	return &commonRepository{}
}

type CommonRepository interface {
	List(dc *gorm.DB, cond query.IQuery) ([]*entity.Deposit, *query.PagingResult, error)
	Insert(dc *gorm.DB, cond *entity.Deposit) error
}

type commonRepository struct{}

func (dao *commonRepository) List(dc *gorm.DB, cond query.IQuery) ([]*entity.Deposit, *query.PagingResult, error) {
	result := make([]*entity.Deposit, 0, cond.Paging().GetSize())
	statement := dc.Model(&entity.Deposit{}).Scopes(db.ParseWhere(cond.Where())).Session(&gorm.Session{})
	// Count must use an unpaginated statement; v2 chains can otherwise retain LIMIT/OFFSET.
	var count int64
	if err := statement.Count(&count).Error; err != nil {
		return nil, nil, err
	}
	if err := statement.Scopes(db.ParsePaging(cond.Paging())).Order("id DESC").Find(&result).Error; err != nil {
		return nil, nil, err
	}
	return result, query.NewPagingResult(cond.Paging(), int(count)), nil
}

func (dao *commonRepository) Insert(dc *gorm.DB, cond *entity.Deposit) error {
	if err := dc.Create(cond).Error; err != nil {
		return err
	}

	return nil
}
