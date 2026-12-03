package deposit

import (
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newAccountRepository() AccountRepository {
	return &accountRepository{}
}

type AccountRepository interface {
	First(dc *gorm.DB, cond query.IQuery) (*entity.BankAccount, error)
}

type accountRepository struct{}

func (dao *accountRepository) First(dc *gorm.DB, cond query.IQuery) (*entity.BankAccount, error) {
	var result entity.BankAccount
	if err := dc.Where(cond.Where()).First(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return &result, nil
}
