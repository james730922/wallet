package scanpay

import (
	"context"
	"time"

	"github.com/james730922/wallet/service/internal/utils/pointer"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
	"github.com/james730922/wallet/service/internal/utils/signs"
	"github.com/james730922/wallet/service/internal/utils/tools"
)

type scanPayCommonOrder struct{}

func (r *scanPayCommonOrder) Handler(ctx context.Context, cond *query.OrderScanPayCreateCond) (int64, error) {
	// 取得單號
	newOrderID := packet.Node.Generate().Int64()
	var orderScanPayID int64

	tx := func(dc *gorm.DB) error {
		id, create, err := r.claimOrder(dc, cond, newOrderID)
		if err != nil {
			logger.ApLog().Error(err)
			return err
		}
		orderScanPayID = id
		if !create {
			return nil
		}

		// 新增關聯單
		_, err = r.order(dc, cond, orderScanPayID)
		if err != nil {
			logger.ApLog().Errorf("err: %s, cond: %s", err, tools.JsonMarshalString(cond))
			return errs.OrderDepositCreateFailed
		}

		return nil
	}

	if err := packet.DB.WithContext(ctx).Transaction(tx); err != nil {
		return 0, err
	}

	return orderScanPayID, nil
}

func (r *scanPayCommonOrder) claimOrder(dc *gorm.DB, cond *query.OrderScanPayCreateCond, newOrderID int64) (int64, bool, error) {
	if cond.RecordID == nil {
		return 0, false, errs.CommonRequestParamInvalid
	}
	now := time.Now().UTC()

	record, err := self.Record.GetScanPayRecordForUpdate(dc, *cond.RecordID)
	if err != nil {
		logger.ApLog().Error(err)
		return 0, false, err
	}

	if !record.Amount.Equal(cond.Amount) {
		return 0, false, errs.CommonRequestParamInvalid
	}

	switch record.Status {
	case entity.ScanPayRecordStatusWaiting:
		// 繼續執行
	case entity.ScanPayRecordStatusTransaction:
		// record row is already locked and record_id is unique. Do not lock order
		// here: payment locks order then record, so doing the reverse would deadlock.
		order, err := repositories.ScanPay.FirstByRecordID(dc, record.ID)
		if err != nil {
			if err == errs.DBNoRow {
				return 0, false, errs.ScanPayRecordStatusError
			}
			return 0, false, err
		}
		id, err := reusableOrderID(order, cond)
		return id, false, err
	case entity.ScanPayRecordStatusDone:
		return 0, false, errs.ScanPayOrderAlreadyDone
	case entity.ScanPayRecordStatusCancel:
		return 0, false, errs.ScanPayOrderCancel
	case entity.ScanPayRecordStatusFailure:
		// Failure record 已永久作廢，不得重用舊 order 或建立新 order。
		return 0, false, errs.ScanPayOrderFailure
	default:
		return 0, false, errs.ScanPayRecordStatusError
	}
	//檢查是否過期
	if record.ExpiredTime.Before(now) {
		return 0, false, errs.ScanPayRecordExpired
	}
	//改成交易中
	updateCond := query.NewUpdate(&query.ScanPayRecordUpdate{
		Status:      pointer.To(entity.ScanPayRecordStatusTransaction),
		UpdatedTime: pointer.To(now),
	}, &query.ScanPayRecordUpdate{
		ID: &record.ID,
	})
	if err := repositories.Record.Update(dc, updateCond); err != nil {
		logger.SysLog().Warnf("err:%v, cond:%v", err, tools.JsonMarshalString(updateCond))
		return 0, false, err
	}

	return newOrderID, true, nil
}

func reusableOrderID(order *entity.OrderScanPay, cond *query.OrderScanPayCreateCond) (int64, error) {
	if order == nil || order.RecordID == nil || cond.RecordID == nil ||
		*order.RecordID != *cond.RecordID ||
		order.MemberID != cond.MemberID ||
		!order.Amount.Equal(cond.Amount) {
		return 0, errs.ScanPayAddRecordFailed
	}

	switch order.Status {
	case entity.OrderScanPayStatusEnumTransaction:
		return order.ID, nil
	case entity.OrderScanPayStatusEnumSuccess:
		return 0, errs.ScanPayOrderAlreadyDone
	case entity.OrderScanPayStatusEnumCancel:
		return 0, errs.ScanPayOrderCancel
	case entity.OrderScanPayStatusEnumFailure:
		// Failure order 已永久作廢，不得重試。
		return 0, errs.ScanPayOrderFailure
	default:
		return 0, errs.ScanPayAddRecordFailed
	}
}

func (r *scanPayCommonOrder) order(dc *gorm.DB, cond *query.OrderScanPayCreateCond, orderScanPayID int64) (*entity.OrderScanPay, error) {
	now := time.Now().UTC()
	orderScanPay := &entity.OrderScanPay{
		ID:              orderScanPayID,
		MemberID:        cond.MemberID,
		Amount:          cond.Amount,
		Status:          entity.OrderScanPayStatusEnumTransaction,
		RecordID:        cond.RecordID,
		Brand:           pointer.Value(cond.Brand),
		MerchantOrderID: pointer.Value(cond.MerchantOrderID),
		SourceOrderID:   pointer.Value(cond.SourceOrderID),
		Content:         pointer.Value(cond.Content),
		AddedTime:       now,
		UpdatedTime:     now,
	}

	orderScanPay.Sign = signs.OrderScanPay(orderScanPay)

	if err := repositories.ScanPay.Insert(dc, orderScanPay); err != nil {
		return nil, err
	}

	return orderScanPay, nil
}
