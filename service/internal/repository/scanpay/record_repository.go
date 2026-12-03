package scanpay

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/db"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newScanPayRecordRepository() ScanPayRecordRepository {
	return &scanPayRecordRepository{}
}

type ScanPayRecordRepository interface {
	First(dc *gorm.DB, id int64) (*entity.ScanPayRecord, error)
	FirstForUpdate(dc *gorm.DB, id int64) (*entity.ScanPayRecord, error)
	Update(dc *gorm.DB, cond query.IUpdate) error
}

type scanPayRecordRepository struct {
	entity.ScanPayRecord
}

func (dao *scanPayRecordRepository) First(dc *gorm.DB, id int64) (*entity.ScanPayRecord, error) {
	var result entity.ScanPayRecord
	err := dc.
		Where("id = ?", id).
		First(&result).Error
	if err != nil {
		return &result, err
	}
	return &result, err
}

func (dao *scanPayRecordRepository) FirstForUpdate(dc *gorm.DB, id int64) (*entity.ScanPayRecord, error) {
	var result entity.ScanPayRecord

	if err := dc.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", id).First(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return &result, nil
}

func (dao *scanPayRecordRepository) Update(dc *gorm.DB, cond query.IUpdate) error {
	cmd := dc.Table(dao.TableName()).
		Scopes(db.ParseWhere(cond.Where())).
		Updates(cond.Update())

	if err := cmd.Error; err != nil {
		return errs.ConvertDB(err)
	}
	if cmd.RowsAffected == 0 {
		return errs.DBUpdateZeroRow
	}

	return nil
}
