package deposit

import (
	"context"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newDepositConfig() IDepositConfig {
	return &depositConfigUseCase{}
}

type IDepositConfig interface {
	// GetDepositConfigForMember 取得某會員的紅利設定（已經過綜合判斷）
	GetDepositConfigForMember(memberID int64) (*entity.DepositConfigForMember, error)
	// GetDepositConfigForMemberLevel 取得某會員層級的紅利設定（已經過綜合判斷）
	GetDepositConfigForMemberLevel(memberLevel int64) (*entity.DepositConfigForMemberLevel, error)

	// GetDepositBaseConfig 取得-全站
	GetDepositBaseConfig(ctx context.Context) (*entity.DepositConfig, error)

	// GetDepositMemberLevelConfig 取得-依據會員級別
	GetDepositMemberLevelConfig(query *query.DepositConfigMemberLevelQuery) (*entity.DepositConfigMemberLevel, error)
	// GetDepositMemberConfig 取得-依據會員個人
	GetDepositMemberConfig(memberID int64) (*entity.DepositConfigMember, error)
}

type depositConfigUseCase struct {
	forMember      *depositConfigForMember
	forMemberLevel *depositConfigForMemberLevel
	getBase        *depositConfigGetBase
	getMemberLevel *depositConfigGetMemberLevel
}

func (uc *depositConfigUseCase) GetDepositConfigForMember(memberID int64) (*entity.DepositConfigForMember, error) {
	return uc.forMember.Handler(memberID)
}

func (uc *depositConfigUseCase) GetDepositConfigForMemberLevel(memberLevel int64) (*entity.DepositConfigForMemberLevel, error) {
	return uc.forMemberLevel.Handler(memberLevel)
}

func (uc *depositConfigUseCase) GetDepositBaseConfig(ctx context.Context) (*entity.DepositConfig, error) {
	return uc.getBase.Handler(ctx)
}

func (uc *depositConfigUseCase) GetDepositMemberLevelConfig(query *query.DepositConfigMemberLevelQuery) (*entity.DepositConfigMemberLevel, error) {
	configs, err := uc.getMemberLevel.Handler(query)
	if err != nil {
		logger.ApLog().Error(err)
		return nil, err
	}

	// 由於此方法只返回一筆層級資訊，故在 return
	if len(configs) != 0 {
		if configs[0] != nil {
			return configs[0], nil
		}
	}
	return nil, errs.DBNoRow
}

func (uc *depositConfigUseCase) GetDepositMemberConfig(memberID int64) (*entity.DepositConfigMember, error) {
	config, err := repositories.ConfigMember.First(packet.DB.Session(&gorm.Session{NewDB: true}), memberID)
	if err != nil {
		return nil, errs.ConvertDB(err)
	}

	return config, nil
}
