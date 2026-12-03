package scanpay

import (
	"time"

	"github.com/james730922/wallet/service/internal/utils/pointer"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newScanPayRepository() ScanPayRepository {
	return &scanPayRepository{}
}

type ScanPayRepository interface {
	FirstForUpdate(dc *gorm.DB, cond *query.OrderScanPayToPayCond) (*entity.OrderScanPay, error)
	FirstByIDForUpdate(dc *gorm.DB, id int64) (*entity.OrderScanPay, error)
	FirstByRecordID(dc *gorm.DB, recordID int64) (*entity.OrderScanPay, error)
	ListStaleTransactionIDs(dc *gorm.DB, updatedBefore time.Time, limit int) ([]int64, error)
	Insert(dc *gorm.DB, cond *entity.OrderScanPay) error
	Update(dc *gorm.DB, cond query.IUpdate) error
}

func (dao *scanPayRepository) FirstByIDForUpdate(dc *gorm.DB, id int64) (*entity.OrderScanPay, error) {
	var result entity.OrderScanPay
	if err := dc.
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", id).
		First(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return &result, nil
}

type scanPayRepository struct {
	entity.OrderScanPay
}

func (dao *scanPayRepository) FirstForUpdate(dc *gorm.DB, cond *query.OrderScanPayToPayCond) (*entity.OrderScanPay, error) {
	var result entity.OrderScanPay
	updateCond := query.NewQuery(
		query.OrderScanPayFirstForUpdateQuery{
			ID:       pointer.To(cond.ID),
			MemberID: cond.MemberID,
			Amount:   cond.Amount,
		},
	)
	if err := dc.
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where(updateCond.Where()).
		First(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return &result, nil
}

func (dao *scanPayRepository) FirstByRecordID(dc *gorm.DB, recordID int64) (*entity.OrderScanPay, error) {
	var result entity.OrderScanPay
	if err := dc.
		Where("record_id = ?", recordID).
		First(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return &result, nil
}

func (dao *scanPayRepository) ListStaleTransactionIDs(dc *gorm.DB, updatedBefore time.Time, limit int) ([]int64, error) {
	result := make([]int64, 0, limit)
	if err := dc.
		Model(&entity.OrderScanPay{}).
		Where("status = ? AND updated_time < ?", entity.OrderScanPayStatusEnumTransaction, updatedBefore).
		Order("updated_time ASC").
		Limit(limit).
		Pluck("id", &result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return result, nil
}

func (dao *scanPayRepository) Insert(dc *gorm.DB, cond *entity.OrderScanPay) error {
	if err := dc.Create(cond).Error; err != nil {
		return errs.ConvertDB(err)
	}

	return nil
}

func (dao *scanPayRepository) Update(dc *gorm.DB, cond query.IUpdate) error {
	cmd := dc.Table(dao.TableName()).
		Where(cond.Where()).
		Updates(cond.Update())
	if err := cmd.Error; err != nil {
		return errs.ConvertDB(err)
	}
	if cmd.RowsAffected == 0 {
		return errs.DBUpdateZeroRow
	}

	return nil
}
