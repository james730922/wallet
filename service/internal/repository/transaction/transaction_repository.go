package transaction

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/db"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newTransactionRepository() TransactionRepository {
	return &transactionRepository{}
}

type TransactionRepository interface {
	InsertTransaction(dc *gorm.DB, ctx context.Context, cond *entity.Transaction) error
	List(dc *gorm.DB, cond *query.TransactionQuery) ([]*entity.Transaction, *query.PagingResult, error)
	First(dc *gorm.DB, id int64) (*entity.Transaction, error)
	FirstBySource(dc *gorm.DB, sourceType entity.TransactionSourceType, sourceID int64) (*entity.Transaction, error)
	SumWithoutPaging(dc *gorm.DB, cond *query.TransactionQuery) (decimal.Decimal, error)
	GetLatestRecord(dc *gorm.DB, memberID int64, dateTime time.Time) (*entity.Transaction, error)
	UpdateTransaction(dc *gorm.DB, cond *query.Update) error
	ListBySourceType(dc *gorm.DB, cond *query.TransactionQuery) ([]*entity.Transaction, error)
}

type transactionRepository struct {
}

func (dao *transactionRepository) InsertTransaction(dc *gorm.DB, _ context.Context, cond *entity.Transaction) error {
	if err := dc.Create(cond).Error; err != nil {
		return errs.ConvertDB(err)
	}

	return nil
}

func (dao *transactionRepository) UpdateTransaction(dc *gorm.DB, cond *query.Update) error {
	if err := dc.Model(entity.Transaction{}).
		Scopes(db.ParseWhere(cond.Where())).
		Updates(cond.Update()).
		Error; err != nil {
		return errs.ConvertDB(err)
	}
	return nil
}

func (dao *transactionRepository) SumWithoutPaging(dc *gorm.DB, cond *query.TransactionQuery) (decimal.Decimal, error) {
	type sumResult struct {
		Total decimal.Decimal
	}

	result := sumResult{}

	statement := dc.Table(entity.Transaction{}.TableName()).Select("COALESCE(SUM(transaction.amount), 0) as total")

	if cond.CountryCode != nil || cond.Mobile != nil || cond.MemberName != nil {
		statement = statement.Joins("INNER JOIN member_mapping ON transaction.member_id = member_mapping.id")
	}

	iQuery := query.NewQuery(cond)

	if err := statement.
		Scopes(db.ParseWhere(iQuery.Where())).
		Find(&result).
		Error; err != nil {
		logger.ApLog().Error(err)
		return decimal.Zero, errs.ConvertDB(err)
	}

	return result.Total, nil
}

func (dao *transactionRepository) List(dc *gorm.DB, cond *query.TransactionQuery) ([]*entity.Transaction, *query.PagingResult, error) {
	statement := dc.Table(entity.Transaction{}.TableName())

	if cond.CountryCode != nil || cond.Mobile != nil || cond.MemberName != nil {
		statement = statement.Joins("INNER JOIN member_mapping ON transaction.member_id = member_mapping.id")
	}

	iQuery := query.NewQuery(cond)
	statement = statement.Scopes(db.ParseWhere(iQuery.Where())).Session(&gorm.Session{})
	result := make([]*entity.Transaction, 0, iQuery.Paging().GetSize())
	var count int64
	if err := statement.Count(&count).Error; err != nil {
		return nil, nil, errs.ConvertDB(err)
	}
	if err := statement.Select("transaction.*").Scopes(db.ParsePaging(iQuery.Paging())).Order("transaction.id DESC").Find(&result).Error; err != nil {
		return nil, nil, errs.ConvertDB(err)
	}
	return result, query.NewPagingResult(iQuery.Paging(), int(count)), nil
}

func (dao *transactionRepository) ListBySourceType(dc *gorm.DB, cond *query.TransactionQuery) ([]*entity.Transaction, error) {
	statement := dc.Table(entity.Transaction{}.TableName())
	iQuery := query.NewQuery(cond)
	var result []*entity.Transaction

	if err := statement.
		Scopes(db.ParseWhere(iQuery.Where())).
		Find(&result).
		Error; err != nil {
		logger.ApLog().Error(err)
		return nil, errs.ConvertDB(err)
	}

	return result, nil
}

func (dao *transactionRepository) First(dc *gorm.DB, id int64) (*entity.Transaction, error) {
	var result entity.Transaction

	if err := dc.Where("id = ?", id).First(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return &result, nil
}

func (dao *transactionRepository) FirstBySource(dc *gorm.DB, sourceType entity.TransactionSourceType, sourceID int64) (*entity.Transaction, error) {
	var result entity.Transaction

	if err := dc.
		Where("source_type = ? AND source_id = ?", sourceType, sourceID).
		First(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return &result, nil
}

func (dao *transactionRepository) GetLatestRecord(dc *gorm.DB, memberID int64, dateTime time.Time) (*entity.Transaction, error) {
	result := &entity.Transaction{}

	if err := dc.Where("member_id = ? AND added_time <= ?", memberID, dateTime).
		Order("added_time DESC").First(result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return result, nil
}
