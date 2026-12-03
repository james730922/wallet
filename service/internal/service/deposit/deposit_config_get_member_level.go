package deposit

import (
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/cache"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
	"github.com/james730922/wallet/service/internal/utils/tools"
)

type depositConfigGetMemberLevel struct {
}

func (hd *depositConfigGetMemberLevel) Handler(cond *query.DepositConfigMemberLevelQuery) ([]*entity.DepositConfigMemberLevel, error) {
	cache, ok := hd.getCache()
	if !ok {
		tmp, err := hd.getFromDB(packet.DB.Session(&gorm.Session{NewDB: true}))
		if err != nil {
			logger.ApLog().Error(err)
			return nil, err
		}
		cache = tmp
	}

	return hd.filter(cache, cond), nil
}

func (hd *depositConfigGetMemberLevel) getCache() ([]*entity.DepositConfigMemberLevel, bool) {
	tmp, ok := cache.Cache().Get(cache.KeyDepositConfigMemberLevel)
	if !ok {
		return nil, false
	}

	cache, ok := tmp.([]*entity.DepositConfigMemberLevel)
	if !ok {
		return nil, false
	}

	return cache, true
}
func (hd *depositConfigGetMemberLevel) getFromDB(dc *gorm.DB) ([]*entity.DepositConfigMemberLevel, error) {
	config, err := repositories.ConfigMemberLevel.List(dc, &query.DepositConfigMemberLevelQuery{})
	if err != nil {
		logger.ApLog().Error(err)
		return nil, errs.CommonNoData
	}

	cache.Cache().Set(cache.KeyDepositConfigMemberLevel, config, 0)
	return config, nil
}

func (hd *depositConfigGetMemberLevel) filter(cache []*entity.DepositConfigMemberLevel, cond *query.DepositConfigMemberLevelQuery) []*entity.DepositConfigMemberLevel {
	filteredCache := make([]*entity.DepositConfigMemberLevel, 0, len(cache))
	for _, item := range cache {
		if cond.MemberLevels != nil && len(*cond.MemberLevels) > 0 && !tools.Int64InSlice(*cond.MemberLevels, item.MemberLevel) {
			continue
		}
		if cond.Statuses != nil && len(*cond.Statuses) > 0 && !tools.IntInSlice(*cond.Statuses, int(item.Status)) {
			continue
		}
		if cond.Status != nil && *cond.Status != int(item.Status) {
			continue
		}
		if cond.StartAtAddedTime != nil && !item.AddedTime.After(*cond.StartAtAddedTime) {
			continue
		}
		if cond.EndAtAddedTime != nil && !item.AddedTime.Before(*cond.EndAtAddedTime) {
			continue
		}
		filteredCache = append(filteredCache, item)
	}
	return filteredCache
}
