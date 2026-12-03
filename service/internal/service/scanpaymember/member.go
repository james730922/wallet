package scanpaymember

import (
	"context"

	"github.com/james730922/wallet/service/internal/dto/request"
	"github.com/james730922/wallet/service/internal/dto/response"
)

func newScanPayMember() IMember {
	return &scanPayMemberUseCase{}
}

type IMember interface {
	Scan(ctx context.Context, req *request.ScanPayScanRequest) (*response.ScanPayScanResponse, error)
	Pay(ctx context.Context, req *request.ScanPayAddPayRequest) (*response.ScanPayAddPayResponse, error)
	UploadQRCode(ctx context.Context, req *request.ScanPayScanRequest) (*response.ScanPayScanResponse, error)
}

type scanPayMemberUseCase struct {
	scan   *scanPayScan
	pay    *scanPayPay
	qrcode *scanPayQRCode
}

func (uc scanPayMemberUseCase) Scan(ctx context.Context, req *request.ScanPayScanRequest) (*response.ScanPayScanResponse, error) {
	return uc.scan.Handler(ctx, req)
}

func (uc scanPayMemberUseCase) Pay(ctx context.Context, req *request.ScanPayAddPayRequest) (*response.ScanPayAddPayResponse, error) {
	return uc.pay.Handler(ctx, req)
}

func (uc scanPayMemberUseCase) UploadQRCode(ctx context.Context, req *request.ScanPayScanRequest) (*response.ScanPayScanResponse, error) {
	return uc.qrcode.Handler(ctx, req)
}
