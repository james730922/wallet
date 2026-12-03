package transactionmember

import (
	"context"
	"gorm.io/gorm"
	"strconv"
	"time"

	"github.com/james730922/wallet/service/internal/dto/enums"
	"github.com/james730922/wallet/service/internal/dto/request"
	"github.com/james730922/wallet/service/internal/dto/response"
	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/ctxs"
	"github.com/james730922/wallet/service/internal/utils/errs"
	"github.com/james730922/wallet/service/internal/utils/tools"
)

type memberList struct{}

func (de *memberList) Handler(ctx context.Context, req *request.TransactionRequest) (*response.TransactionListResponse, error) {
	cond, err := de.getCond(ctx, req)
	if err != nil {
		return nil, err
	}

	txns, paging, err := packet.Transaction.ListWithPaging(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx), cond)
	if err != nil {
		logger.ApLog().Error(err)
		return nil, err
	}

	resp, err := de.arrangeResp(txns, paging)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (de *memberList) getCond(ctx context.Context, req *request.TransactionRequest) (*query.TransactionQuery, error) {
	memberID, ok := ctxs.GetMemberID(ctx)
	if !ok {
		return nil, errs.CommonNoMemberID
	}

	result := &query.TransactionQuery{
		Paging:   query.NewPaging(int(req.Paging.GetPageIndex()), int(req.Paging.GetPageSize())),
		MemberID: &memberID,
	}

	var sourceTypes []int

	switch req.Class {
	case enums.TransactionClassTypeDeposit:
		sourceTypes = append(sourceTypes,
			int(entity.TransactionSourceTypeDepositBonus),
			int(entity.TransactionSourceTypeDeposit))
		result.SourceTypes = &sourceTypes
	case enums.TransactionClassTypeScanpay:
		sourceTypes = append(sourceTypes,
			int(entity.TransactionSourceTypeScanPayConfirm),
		)
		result.SourceTypes = &sourceTypes
	default:
	}

	return result, nil
}

func (de *memberList) arrangeResp(txns []*entity.Transaction, paging *query.PagingResult) (*response.TransactionListResponse, error) {
	var data []*response.TransactionListItem
	for _, v := range txns {
		data = append(data, &response.TransactionListItem{
			Id:             strconv.FormatInt(v.ID, 10),
			Class:          v.SourceType.ClassName(),
			SourceType:     v.SourceType.Name(),
			Amount:         tools.DecimalToFloat64(v.Amount),
			ChangedBalance: tools.DecimalToFloat64(v.ChangedBalance),
			AddedTime:      v.AddedTime.UTC().Format(time.RFC3339Nano),
			BrandName:      "",
		})
	}

	page := &response.PagingResponse{
		PageIndex: int32(paging.Index),
		PageSize:  int32(paging.Size),
		TotalPage: int32(paging.TotalPage),
		TotalRow:  int64(paging.TotalRow),
	}

	resp := &response.TransactionListResponse{
		Paging: page,
		Data:   data,
	}

	return resp, nil
}
