package transaction

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/repository/query"
)

func newCommon() ICommon {
	return &commonUseCase{}
}

type ICommon interface {
	GetOneByID(dc *gorm.DB, id int64) (*entity.Transaction, error)
	ListWithPaging(dc *gorm.DB, query *query.TransactionQuery) ([]*entity.Transaction, *query.PagingResult, error)
	SumWithoutPaging(dc *gorm.DB, query *query.TransactionQuery) (decimal.Decimal, error)
	GetLatestRecord(dc *gorm.DB, memberID int64, dateTime time.Time) (*entity.Transaction, error)

	insertTransaction(dc *gorm.DB, ctx context.Context, m *entity.Transaction) error
	ListBySourceType(dc *gorm.DB, query *query.TransactionQuery) ([]*entity.Transaction, error)
	UpdateTransaction(dc *gorm.DB, cond *query.Update) error
}

type commonUseCase struct {
}

func (uc *commonUseCase) GetOneByID(dc *gorm.DB, id int64) (*entity.Transaction, error) {
	return repositories.Transaction.First(dc, id)
}

func (uc *commonUseCase) ListWithPaging(dc *gorm.DB, query *query.TransactionQuery) ([]*entity.Transaction, *query.PagingResult, error) {
	return repositories.Transaction.List(dc, query)
}

func (uc *commonUseCase) SumWithoutPaging(dc *gorm.DB, query *query.TransactionQuery) (decimal.Decimal, error) {
	return repositories.Transaction.SumWithoutPaging(dc, query)
}

func (uc *commonUseCase) GetLatestRecord(dc *gorm.DB, memberID int64, dateTime time.Time) (*entity.Transaction, error) {
	return repositories.Transaction.GetLatestRecord(dc, memberID, dateTime)
}

func (uc *commonUseCase) insertTransaction(dc *gorm.DB, ctx context.Context, m *entity.Transaction) error {
	return repositories.Transaction.InsertTransaction(dc, ctx, m)
}

func (uc *commonUseCase) ListBySourceType(dc *gorm.DB, query *query.TransactionQuery) ([]*entity.Transaction, error) {
	return repositories.Transaction.ListBySourceType(dc, query)
}

func (uc *commonUseCase) UpdateTransaction(dc *gorm.DB, cond *query.Update) error {
	return repositories.Transaction.UpdateTransaction(dc, cond)
}
