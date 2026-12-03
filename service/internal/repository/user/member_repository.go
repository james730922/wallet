package user

import (
	"time"

	"gorm.io/gorm"

	"github.com/james730922/wallet/service/internal/entity"
	"github.com/james730922/wallet/service/internal/infrastructure/db"
	"github.com/james730922/wallet/service/internal/repository/query"
	"github.com/james730922/wallet/service/internal/utils/errs"
)

func newMemberRepository() MemberRepository {
	return &memberRepository{}
}

type MemberRepository interface {
	// Insert 建立會員
	Insert(dc *gorm.DB, cond *entity.Member) error
	// First 取得會員資料
	First(dc *gorm.DB, id int64) (*entity.Member, error)
	// Update 更新會員資料
	Update(dc *gorm.DB, cond query.IUpdate) error
	// InsertMapping 建立mapping
	InsertMapping(dc *gorm.DB, cond *entity.MemberMapping) error
	// GetMapping 找會員
	GetMapping(dc *gorm.DB, cond query.IQuery) (*entity.MemberMapping, error)
	// UpdateMapping Update mapping
	UpdateMapping(dc *gorm.DB, mapping *entity.MemberMapping) error
	SetInitialSecurityPasswd(dc *gorm.DB, memberID int64, passwd string) (bool, error)
	IncrementFailedAttempt(dc *gorm.DB, memberID int64) error
	ResetFailedAttempts(dc *gorm.DB, memberID int64) error
}

type memberRepository struct {
}

func (dao *memberRepository) Insert(dc *gorm.DB, cond *entity.Member) error {
	if err := dc.Create(cond).Error; err != nil {
		return errs.ConvertDB(err)
	}
	return nil
}

func (dao *memberRepository) First(dc *gorm.DB, id int64) (*entity.Member, error) {
	var result entity.Member

	if err := dc.Where("id = ?", id).First(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return &result, nil
}

func (dao *memberRepository) Update(dc *gorm.DB, cond query.IUpdate) error {
	if err := dc.Model(entity.Member{}).
		Scopes(db.ParseWhere(cond.Where())).
		Updates(cond.Update()).
		Error; err != nil {
		return errs.ConvertDB(err)
	}
	return nil
}

func (dao *memberRepository) InsertMapping(dc *gorm.DB, cond *entity.MemberMapping) error {
	if err := dc.Create(cond).Error; err != nil {
		return errs.ConvertDB(err)
	}

	return nil
}

func (dao *memberRepository) GetMapping(dc *gorm.DB, cond query.IQuery) (*entity.MemberMapping, error) {
	var result entity.MemberMapping

	if err := dc.Where(cond.Where()).First(&result).Error; err != nil {
		return nil, errs.ConvertDB(err)
	}

	return &result, nil
}

func (dao *memberRepository) UpdateMapping(dc *gorm.DB, mapping *entity.MemberMapping) error {
	if err := dc.Save(mapping).Error; err != nil {
		return errs.ConvertDB(err)
	}

	return nil
}

func (dao *memberRepository) SetInitialSecurityPasswd(dc *gorm.DB, memberID int64, passwd string) (bool, error) {
	result := dc.Model(&entity.MemberMapping{}).
		Where("id = ? AND COALESCE(security_passwd, '') = ''", memberID).
		Updates(map[string]interface{}{
			"security_passwd": passwd,
			"updated_time":    time.Now().UTC(),
		})
	if result.Error != nil {
		return false, errs.ConvertDB(result.Error)
	}
	return result.RowsAffected == 1, nil
}

func (dao *memberRepository) IncrementFailedAttempt(dc *gorm.DB, memberID int64) error {
	result := dc.Model(&entity.Member{}).
		Where("id = ?", memberID).
		UpdateColumn("failed_attempt_count", gorm.Expr("failed_attempt_count + 1"))
	if result.Error != nil {
		return errs.ConvertDB(result.Error)
	}
	return nil
}

func (dao *memberRepository) ResetFailedAttempts(dc *gorm.DB, memberID int64) error {
	result := dc.Model(&entity.Member{}).
		Where("id = ?", memberID).
		UpdateColumn("failed_attempt_count", 0)
	if result.Error != nil {
		return errs.ConvertDB(result.Error)
	}
	return nil
}
