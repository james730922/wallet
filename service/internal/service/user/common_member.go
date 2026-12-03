package user

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/james730922/wallet/service/internal/utils/pointer"
	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/logger"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/service/wallet"
	"github.com/james730922/wallet/service/internal/utils/errs"
	"github.com/james730922/wallet/service/internal/utils/password"
)

func newMemberCommon() IMemberCommon {
	return &memberCommonUseCase{}
}

type IMemberCommon interface {
	// Find 用手機號找會員
	Find(ctx context.Context, countryCode, mobile string) (*entity.Member, error)
	// FindMobile 找會員手機
	FindMobile(ctx context.Context, id int64) (*entity.MemberMapping, error)
	// Get 取得會員資料
	Get(ctx context.Context, id int64) (*entity.Member, error)
	// CreateWithPasswd 建立會員以密碼登錄
	CreateWithPasswd(ctx context.Context, countryCode, mobile, passwd, qq, name string) (*entity.Member, error)
	// Update 更新登入狀態或最後登入時間
	Update(ctx context.Context, cond *query.MemberUpdateCond) error
	// FindMapping 找mapping
	FindMapping(ctx context.Context, cond *query.MemberMappingQuery) (*entity.MemberMapping, error)
	FindMappingWithMobile(ctx context.Context, countryCode, mobile string) (*entity.MemberMapping, error)
	FindMappingWithQQ(ctx context.Context, qq string) (*entity.MemberMapping, error)
	UpdateMapping(ctx context.Context, mapping *entity.MemberMapping) error
	SetInitialSecurityPasswd(ctx context.Context, memberID int64, passwd string) (bool, error)
	RecordLoginFailure(ctx context.Context, memberID int64) error
	ResetLoginFailures(ctx context.Context, memberID int64) error
	// CheckScanPayPasswd 驗證掃碼支付密碼
	CheckScanPayPasswd(ctx context.Context, pwd string) error
}

type memberCommonUseCase struct {
	checkScanPayPasswd *checkMemberScanPayPasswd
}

func (cm *memberCommonUseCase) Find(ctx context.Context, countryCode, mobile string) (*entity.Member, error) {
	cond := query.MemberMappingQuery{
		CountryCode: pointer.To(countryCode),
		Mobile:      pointer.To(mobile),
	}
	mapping, err := repositories.Member.GetMapping(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx), query.NewQuery(cond))
	if err != nil {
		if err == errs.DBNoRow {
			return nil, err
		}
		logger.ApLog().Errorf("GetMappingByMobile params: [countryCode: %s, mobile: %s], err: %v", countryCode, mobile, err)
		return nil, errs.CommonNoData
	}

	member, err := repositories.Member.First(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx), mapping.ID)
	if err != nil {
		if err == errs.DBNoRow {
			return nil, err
		}
		logger.ApLog().Errorf("Get params: [countryCode: %s, mobile: %s], err: %v", countryCode, mobile, err)
		return nil, errs.CommonNoData
	}

	return member, nil
}

func (cm *memberCommonUseCase) FindMobile(ctx context.Context, id int64) (*entity.MemberMapping, error) {
	cond := query.MemberMappingQuery{
		ID: pointer.To(id),
	}

	return repositories.Member.GetMapping(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx), query.NewQuery(cond))
}

func (cm *memberCommonUseCase) Get(ctx context.Context, id int64) (*entity.Member, error) {
	member, err := repositories.Member.First(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx), id)
	if err != nil {
		if err == errs.DBNoRow {
			return nil, errs.MemberNotFound
		}

		logger.ApLog().Errorf("Get params: [id: %d], err: %v", id, err)
		return nil, err
	}
	return member, nil
}

func (cm *memberCommonUseCase) CreateWithPasswd(ctx context.Context, countryCode, mobile, passwd, qq, name string) (*entity.Member, error) {
	memberID := packet.Node.Generate().Int64()

	now := time.Now().UTC()
	salt := uuid.New().String()
	r := rand.NewSource(time.Now().UTC().UnixNano())
	walletAddress := wallet.GenerateWalletAddress(int(r.Int63()))
	simpleID, err := packet.SimplifyMemberID.Generate()
	if err != nil {
		logger.ApLog().Error(err)
		return nil, err
	}
	passwdHash, err := password.Hash(passwd)
	if err != nil {
		logger.ApLog().Error(err)
		return nil, errs.MemberCreateFailed
	}

	tx := func(tx *gorm.DB) error {
		if err := repositories.Member.InsertMapping(tx, &entity.MemberMapping{
			ID:            memberID,
			CountryCode:   countryCode,
			Mobile:        mobile,
			Name:          name,
			QQ:            qq,
			Passwd:        passwdHash,
			Salt:          salt,
			SimplifyID:    simpleID,
			AddedTime:     now,
			UpdatedTime:   now,
			WalletAddress: walletAddress,
		}); err != nil {
			logger.ApLog().Error(err)
			return errors.New(fmt.Sprintf("Insert mapping params: [countryCode: %s, mobile: %s], err: %v", countryCode, mobile, err))
		}

		// 取得默認會員級別
		memberLevel, err := self.MemberLevel.First(tx, &query.MemberLevelQuery{Default: pointer.To(1)})
		if err != nil {
			logger.ApLog().Error(err)
			return errors.New(fmt.Sprintf("Find default member level err: %v", err))
		}

		// 更新會員分類總數
		cond := &query.MemberLevelUpdate{
			ID:          pointer.To(memberLevel.ID),
			MemberCount: pointer.To(memberLevel.MemberCount + 1),
		}
		if err := self.MemberLevel.Update(tx, cond); err != nil {
			logger.ApLog().Error(err)
			return errors.New(fmt.Sprintf("Update default member level count err: %v", err))
		}

		if err := repositories.Member.Insert(tx, &entity.Member{
			ID:                 memberID,
			LevelCode:          memberLevel.ID,
			Status:             entity.MemberStatusEnabled,
			FailedAttemptCount: 0,
			Remark:             pointer.To(""),
			AddedTime:          now,
			UpdatedTime:        now,
		}); err != nil {
			logger.ApLog().Error(err)
			return errors.New(fmt.Sprintf("Insert member params: [countryCode: %s, mobile: %s], err: %v", countryCode, mobile, err))
		}

		if err := packet.Wallet.Create(tx, memberID); err != nil {
			logger.ApLog().Error(err)
			return errors.New(fmt.Sprintf("Insert wallet params: [countryCode: %s, mobile: %s], err: %v", countryCode, mobile, err))
		}

		return nil
	}

	if err := packet.DB.WithContext(ctx).Transaction(tx); err != nil {
		logger.ApLog().Error(err)
		return nil, errs.MemberCreateFailed
	}

	member, err := repositories.Member.First(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx), memberID)
	if err != nil {
		logger.ApLog().Errorf("Get params: [countryCode: %s, mobile: %s], err: %v", countryCode, mobile, err)
		return nil, errs.MemberCreateFailed
	}

	return member, nil
}

func (cm *memberCommonUseCase) Update(ctx context.Context, cond *query.MemberUpdateCond) error {
	if cond.ID == nil {
		return errs.FrameworkIllegalParameter
	}

	updCond := query.NewUpdate(
		&query.MemberUpdate{
			Status:             cond.Status,
			LastLoginTime:      cond.LastLoginTime,
			FailedAttemptCount: cond.FailedAttemptCount,
			UpdatedTime:        pointer.To(time.Now().UTC()),
		},
		&query.MemberUpdate{ID: cond.ID},
	)
	if err := repositories.Member.Update(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx), updCond); err != nil {
		logger.ApLog().Errorf("Update member login state err: %v", err)
		return errs.CommonNoData
	}
	return nil
}
func (cm *memberCommonUseCase) FindMapping(ctx context.Context, cond *query.MemberMappingQuery) (*entity.MemberMapping, error) {
	mapping, err := repositories.Member.GetMapping(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx), query.NewQuery(cond))
	if err != nil {
		if err == errs.DBNoRow {
			return nil, err
		}
		logger.ApLog().Errorf("FindMapping params: [cond: %v], err: %v", cond, err)
		return nil, errs.CommonNoData
	}

	return mapping, nil
}

func (cm *memberCommonUseCase) FindMappingWithMobile(ctx context.Context, countryCode, mobile string) (*entity.MemberMapping, error) {
	cond := query.MemberMappingQuery{
		CountryCode: pointer.To(countryCode),
		Mobile:      pointer.To(mobile),
	}
	mapping, err := repositories.Member.GetMapping(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx), query.NewQuery(cond))
	if err != nil {
		if err == errs.DBNoRow {
			return nil, err
		}
		logger.ApLog().Errorf("FindMappingWithMobile params: [countryCode: %s, mobile: %s], err: %v", countryCode, mobile, err)
		return nil, errs.CommonNoData
	}

	return mapping, nil
}

func (cm *memberCommonUseCase) FindMappingWithQQ(ctx context.Context, qq string) (*entity.MemberMapping, error) {
	mapping, err := repositories.Member.GetMapping(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx), query.NewQuery(query.MemberMappingQuery{QQ: pointer.To(qq)}))
	if err != nil {
		if err == errs.DBNoRow {
			return nil, err
		}
		logger.ApLog().Error(err)
		return nil, errs.CommonNoData
	}

	return mapping, nil
}

func (cm *memberCommonUseCase) UpdateMapping(ctx context.Context, mapping *entity.MemberMapping) error {
	return repositories.Member.UpdateMapping(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx), mapping)
}

func (cm *memberCommonUseCase) SetInitialSecurityPasswd(ctx context.Context, memberID int64, passwd string) (bool, error) {
	return repositories.Member.SetInitialSecurityPasswd(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx), memberID, passwd)
}

func (cm *memberCommonUseCase) RecordLoginFailure(ctx context.Context, memberID int64) error {
	return repositories.Member.IncrementFailedAttempt(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx), memberID)
}

func (cm *memberCommonUseCase) ResetLoginFailures(ctx context.Context, memberID int64) error {
	return repositories.Member.ResetFailedAttempts(packet.DB.Session(&gorm.Session{NewDB: true}).WithContext(ctx), memberID)
}

func (cm *memberCommonUseCase) CheckScanPayPasswd(ctx context.Context, pwd string) error {
	return cm.checkScanPayPasswd.Handler(ctx, pwd)
}
