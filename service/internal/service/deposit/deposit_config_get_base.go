package deposit

import (
	"context"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/cache"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

type depositConfigGetBase struct {
}

func (ad *depositConfigGetBase) Handler(ctx context.Context) (*entity.DepositConfig, error) {
	result, ok := ad.checkCache(cache.KeyDepositConfig)
	if !ok {
		config, err := ad.fetch(ctx)
		if err != nil {
			return nil, err
		}
		result = config
	}

	return result, nil
}

func (ad *depositConfigGetBase) fetch(ctx context.Context) (*entity.DepositConfig, error) {
	result, ok := ad.checkCache(cache.KeyDepositConfig)
	if !ok {
		config, err := ad.getDepositConfig(ctx)
		if err != nil {
			logger.ApLog().Error(err)
			return nil, err
		}
		cache.Cache().Set(cache.KeyDepositConfig, config, 0)
		result = config
	}

	return result, nil
}

func (ad *depositConfigGetBase) checkCache(key string) (*entity.DepositConfig, bool) {
	data, ok := cache.Cache().Get(key)
	if !ok {
		return nil, ok
	}
	result := data.(*entity.DepositConfig)
	return result, ok
}

func (ad *depositConfigGetBase) getDepositConfig(ctx context.Context) (*entity.DepositConfig, error) {
	result, err := repositories.Config.First(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx))
	if err != nil {
		logger.ApLog().Error(err)
		return nil, errs.CommonNoData
	}

	return result, nil
}
