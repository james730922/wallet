package auth

import (
	"context"

	"github.com/james730922/wallet/service/internal/dto/enums"
	"github.com/james730922/wallet/service/internal/dto/response"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/utils/ctxs"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newLoginMemberLogout() *loginMemberLogout {
	return &loginMemberLogout{}
}

type loginMemberLogout struct{}

// Handler 登出
func (hd *loginMemberLogout) Handler(ctx context.Context) (*response.LogoutResponse, error) {
	resp := &response.LogoutResponse{
		Status: enums.LogoutStatusFailure,
	}
	memberID, ok := ctxs.GetMemberID(ctx)
	if !ok {
		logger.ApLog().Error(errs.CommonNoMemberID)
		return resp, errs.CommonNoMemberID
	}

	// 取得會員
	member, err := packet.Member.Get(ctx, memberID)
	if err != nil {
		logger.ApLog().Error(err)
		return resp, errs.MemberNotFound
	}

	// 刪token
	if err := self.Token.DeleteMemberByID(ctx, memberID); err != nil {
		logger.ApLog().Error(err)
		return resp, errs.AuthTokenDelFailed
	}

	// 暫存表
	self.memberRepository.DeleteByID(member.ID)
	resp.Status = enums.LogoutStatusSuccess

	return resp, nil
}
