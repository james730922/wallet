package deposit

import (
	"context"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

type depositConfigForMemberLevel struct {
}

func (hd *depositConfigForMemberLevel) Handler(memberLevel int64) (*entity.DepositConfigForMemberLevel, error) {
	// 取得全站佣金設定
	baseConf, err := self.DepositConfig.GetDepositBaseConfig(context.TODO())
	if err != nil {
		logger.ApLog().Error(err)
		return nil, err
	}

	result := &entity.DepositConfigForMemberLevel{
		MemberLevel: memberLevel,
		Bonus:       baseConf.Bonus,
	}

	// 取得層級佣金設定
	if memberLevelConf, err := self.DepositConfig.GetDepositMemberLevelConfig(&query.DepositConfigMemberLevelQuery{
		MemberLevels: &[]int64{memberLevel},
		Statuses:     &[]int{int(entity.DepositConfigStatusClosed), int(entity.DepositConfigStatusEnabled)},
	}); err != nil {
		if err != errs.DBNoRow {
			logger.ApLog().Error(err)
			return nil, err
		}
	} else if memberLevelConf.Status == entity.DepositConfigStatusEnabled {
		if memberLevelConf.Bonus != nil {
			result.Bonus = *memberLevelConf.Bonus
		}
	}

	return result, nil
}
