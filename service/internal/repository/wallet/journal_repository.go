package wallet

import (
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newJournalRepository() JournalRepository {
	return &journalRepository{}
}

type JournalRepository interface {
	Insert(dc *gorm.DB, journal *entity.JournalMemberWallet) error
}

type journalRepository struct{}

func (dao *journalRepository) Insert(dc *gorm.DB, journal *entity.JournalMemberWallet) error {
	if err := dc.Create(journal).Error; err != nil {
		return errs.ConvertDB(err)
	}

	return nil
}
