package scanpay

import (
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/db"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newScanPayMappingRepository() ScanPayMappingRepository {
	return &scanPayMappingRepository{}
}

type ScanPayMappingRepository interface {
	First(dc *gorm.DB, query query.IQuery) (*entity.ScanPayMapping, error)
}

type scanPayMappingRepository struct {
	entity.ScanPayMapping
}

func (dao *scanPayMappingRepository) First(dc *gorm.DB, query query.IQuery) (*entity.ScanPayMapping, error) {
	result := &entity.ScanPayMapping{}

	if err := dc.
		Scopes(db.ParseWhere(query.Where())).
		First(result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return result, nil
}
