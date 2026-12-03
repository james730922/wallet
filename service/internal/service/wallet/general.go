package wallet

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/utils/errs"
	"github.com/james730922/wallet/service/internal/utils/signs"
)

func newGeneral() IGeneral {
	return &generalUseCase{}
}

type IGeneral interface {
	Get(dc *gorm.DB, memberID int64) (*entity.WalletMember, error)
	GetForUpdate(dc *gorm.DB, memberID int64) (*entity.WalletMember, error)
	Create(dc *gorm.DB, memberID int64) error
}

type generalUseCase struct {
}

func (uc *generalUseCase) Get(dc *gorm.DB, memberID int64) (*entity.WalletMember, error) {
	memberWallet, err := repositories.Wallet.First(dc, memberID)
	if err != nil {
		logger.ApLog().Error(err)
		return nil, errs.WalletMemberNoFound
	}

	return memberWallet, nil
}

func (uc *generalUseCase) GetForUpdate(dc *gorm.DB, memberID int64) (*entity.WalletMember, error) {
	memberWallet, err := repositories.Wallet.FirstForUpdate(dc, memberID)
	if err != nil {
		logger.ApLog().Error(err)
		return nil, errs.WalletMemberNoFound
	}

	return memberWallet, nil
}

func (uc *generalUseCase) Create(dc *gorm.DB, memberID int64) error {
	now := time.Now().UTC()

	walletMember := &entity.WalletMember{
		MemberID:    memberID,
		Balance:     decimal.Zero,
		AddedTime:   now,
		UpdatedTime: now,
	}

	walletMember.Sign = signs.WalletMember(walletMember)

	if err := repositories.Wallet.Insert(dc, walletMember); err != nil {
		logger.ApLog().Error(err)
		return errs.WalletMemberCreateFailed
	}

	return nil
}
