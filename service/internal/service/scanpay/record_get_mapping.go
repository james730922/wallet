package scanpay

import (
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/repository/query"
)

func newGetScanPayMapping() *commonGetScanPayMapping {
	return &commonGetScanPayMapping{}
}

type commonGetScanPayMapping struct {
}

func (hd *commonGetScanPayMapping) Handler(dc *gorm.DB, filter *query.ScanPayMappingQuery) (*entity.ScanPayMapping, error) {
	cond := query.NewQuery(filter)

	result, err := repositories.Mapping.First(dc, cond)
	if err != nil {
		logger.ApLog().Error(err)
		return nil, err
	}
	return result, nil
}
