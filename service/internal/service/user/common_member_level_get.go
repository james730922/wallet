package user

import (
	"context"
	"gorm.io/gorm"
	"sync"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/cache"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/repository/query"
)

func newMemberLevelCommonGet() *memberLevelCommonGet {
	return &memberLevelCommonGet{}
}

type memberLevelCommonGet struct {
	mx sync.Mutex
}

// Handler 取得分級
func (m *memberLevelCommonGet) Handler(ctx context.Context, cond *query.MemberLevelQuery) ([]*entity.MemberLevel, error) {
	items, ok := m.getCache(ctx)
	if !ok {
		tmp, err := m.get(ctx)
		if err != nil {
			return nil, err
		}
		items = tmp
	}

	return m.find(items, cond), nil
}

func (m *memberLevelCommonGet) getCache(ctx context.Context) ([]*entity.MemberLevel, bool) {
	tmp, ok := cache.Cache().Get(cache.KeyMemberLevel)
	if !ok {
		return nil, false
	}

	return tmp.([]*entity.MemberLevel), true
}

func (m *memberLevelCommonGet) get(ctx context.Context) ([]*entity.MemberLevel, error) {
	m.mx.Lock()
	defer m.mx.Unlock()

	tmp, ok := m.getCache(ctx)
	if ok {
		return tmp, nil
	}

	items, err := repositories.MemberLevel.List(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx))
	if err != nil {
		return nil, err
	}

	if err := cache.Cache().Add(cache.KeyMemberLevel, items, 0); err != nil {
		logger.ApLog().Error(err)
	}

	return items, nil
}

func (m *memberLevelCommonGet) find(source []*entity.MemberLevel, cond *query.MemberLevelQuery) []*entity.MemberLevel {
	var result []*entity.MemberLevel
	for _, item := range source {
		if cond.ID != nil && item.ID != *cond.ID {
			continue
		}
		if cond.Name != nil && item.Name != *cond.Name {
			continue
		}
		if cond.Visible != nil && int(item.Visible) != *cond.Visible {
			continue
		}
		if cond.Status != nil && int(item.Status) != *cond.Status {
			continue
		}
		result = append(result, item)
	}
	return result
}

func (m *memberLevelCommonGet) copy(from []*entity.MemberLevel) []*entity.MemberLevel {
	to := make([]*entity.MemberLevel, 0, len(from))

	for _, fromSource := range from {
		to = append(to, &entity.MemberLevel{
			ID:          fromSource.ID,
			Name:        fromSource.Name,
			Status:      fromSource.Status,
			MemberCount: fromSource.MemberCount,
			Sort:        fromSource.Sort,
			Note:        fromSource.Note,
			Default:     fromSource.Default,
			AdminID:     fromSource.AdminID,
			Visible:     fromSource.Visible,
			AddedTime:   fromSource.AddedTime,
			UpdatedTime: fromSource.UpdatedTime,
		})
	}

	return to
}
