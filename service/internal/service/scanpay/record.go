package scanpay

import (
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/repository/query"
)

func newRecordCommon() IRecordCommon {
	return &recordCommonUseCase{
		getScanPayMapping: newGetScanPayMapping(),
	}

}

type IRecordCommon interface {
	GetScanPayMapping(dc *gorm.DB, query *query.ScanPayMappingQuery) (*entity.ScanPayMapping, error)
	GetScanPayRecord(dc *gorm.DB, id int64) (*entity.ScanPayRecord, error)
	GetScanPayRecordForUpdate(dc *gorm.DB, id int64) (*entity.ScanPayRecord, error)
}

type recordCommonUseCase struct {
	getScanPayMapping *commonGetScanPayMapping
}

func (cm *recordCommonUseCase) GetScanPayMapping(dc *gorm.DB, query *query.ScanPayMappingQuery) (*entity.ScanPayMapping, error) {
	return cm.getScanPayMapping.Handler(dc, query)
}

func (cm *recordCommonUseCase) GetScanPayRecord(dc *gorm.DB, id int64) (*entity.ScanPayRecord, error) {
	return repositories.Record.First(dc, id)
}

func (cm *recordCommonUseCase) GetScanPayRecordForUpdate(dc *gorm.DB, id int64) (*entity.ScanPayRecord, error) {
	return repositories.Record.FirstForUpdate(dc, id)
}
