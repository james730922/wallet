package scanpay

import (
	"context"
	"sync"

	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/repository/query"
)

type cacheScanPayRecordMapping struct {
	mx sync.Mutex
	m  sync.Map
}

func (c *cacheScanPayRecordMapping) Get(ctx context.Context, dc *gorm.DB, recordId int64) (*entity.ScanPayMapping, error) {
	if v, ok := c.m.Load(recordId); ok {
		return v.(*entity.ScanPayMapping), nil
	}

	c.mx.Lock()
	defer c.mx.Unlock()

	if v, ok := c.m.Load(recordId); ok {
		return v.(*entity.ScanPayMapping), nil
	}

	scanPayRecordMapping, err := self.Record.GetScanPayMapping(dc.Session(&gorm.Session{NewDB: true}).WithContext(ctx), &query.ScanPayMappingQuery{
		RecordID: &recordId,
	})

	if err != nil {
		logger.ApLog().Warnf("err:%v,[cacheScanPayRecordMapping][get]recordId:%v", err, recordId)
		return nil, err
	}

	c.m.Store(recordId, scanPayRecordMapping)

	return scanPayRecordMapping, nil
}
