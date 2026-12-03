package user

import (
	"context"

	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/cache"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newMemberLevelCommon() IMemberLevelCommon {
	return &memberLevelCommonUseCase{
		get: newMemberLevelCommonGet(),
	}
}

type IMemberLevelCommon interface {
	// First 查找分級
	First(dc *gorm.DB, cond *query.MemberLevelQuery) (*entity.MemberLevel, error)
	// List 列出所有分級
	List(ctx context.Context, cond *query.MemberLevelQuery) ([]*entity.MemberLevel, error)
	// Update 更新註冊時的會員層級人數
	Update(dc *gorm.DB, cond *query.MemberLevelUpdate) error
}
type memberLevelCommonUseCase struct {
	get *memberLevelCommonGet
}

// First 查找分級
func (cm *memberLevelCommonUseCase) First(dc *gorm.DB, cond *query.MemberLevelQuery) (*entity.MemberLevel, error) {
	result, err := repositories.MemberLevel.First(dc, query.NewQuery(cond))
	if err != nil {
		return nil, errs.ConvertDB(err)
	}

	return result, nil
}

// List 列出所有分級
func (cm *memberLevelCommonUseCase) List(ctx context.Context, cond *query.MemberLevelQuery) ([]*entity.MemberLevel, error) {
	return cm.get.Handler(ctx, cond)
}

// Update 更新註冊時的會員層級人數
func (cm *memberLevelCommonUseCase) Update(dc *gorm.DB, cond *query.MemberLevelUpdate) error {
	updCond := query.NewUpdate(
		cond,
		&query.MemberLevelUpdate{
			ID: cond.ID,
		},
	)

	if err := repositories.MemberLevel.Update(dc, updCond); err != nil {
		logger.ApLog().Error(err)
		return errs.DBInsertFailed
	}

	cm.cleanCache()

	return nil
}

func (cm *memberLevelCommonUseCase) cleanCache() {
	cache.Cache().Delete(cache.KeyMemberLevel)
}
