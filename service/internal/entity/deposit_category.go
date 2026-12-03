package entity

import (
	"time"
)

type DepositCategoryStatus int

const (
	DepositCategoryStatusDisable DepositCategoryStatus = 0
	DepositCategoryStatusEnable  DepositCategoryStatus = 1
)

func (d DepositCategoryStatus) StatusName() string {
	names := [...]string{
		"禁用",
		"启用",
	}
	return names[d]
}

type DepositCategory struct {
	ID          int64                 `gorm:"column:id" form:"id" json:"id"`                                     // 入款分類代碼
	Name        string                `gorm:"column:name" form:"name" json:"name"`                               // 分類名
	Type        int                   `gorm:"column:type" form:"type" json:"type"`                               // 入款方法標記
	Image       string                `gorm:"column:image" form:"image" json:"image"`                            // 圖片路徑
	Status      DepositCategoryStatus `gorm:"column:status" form:"status" json:"status,string"`                  // 啟用狀態0=禁用1=啟用
	Sort        int                   `gorm:"column:sort" form:"sort" json:"sort"`                               // 排序
	AddedTime   time.Time             `gorm:"column:added_time" form:"added_time" json:"added_time,int64"`       // 創建時間
	UpdatedTime time.Time             `gorm:"column:updated_time" form:"updated_time" json:"updated_time,int64"` // 修改時間
}

func (DepositCategory) TableName() string {
	return "bank_deposit_category"
}

type BankDepositCategoryItemStatus = int

const (
	BankDepositCategoryItemStatusDisable BankDepositCategoryItemStatus = 0
	BankDepositCategoryItemStatusEnable  BankDepositCategoryItemStatus = 1
)

type BankDepositCategoryItem struct {
	ID          int64                         `gorm:"column:id"`
	CategoryID  int64                         `gorm:"column:category_id"`
	AccountID   int64                         `gorm:"column:account_id"`
	Status      BankDepositCategoryItemStatus `gorm:"column:status"`
	Sort        int                           `gorm:"column:sort"`
	AddedTime   time.Time                     `gorm:"column:added_time"`
	UpdatedTime time.Time                     `gorm:"column:updated_time"`
}

func (BankDepositCategoryItem) TableName() string {
	return "bank_deposit_category_item"
}

type BankDepositCategoryType struct {
	ID     int    `gorm:"column:id"`
	Name   string `gorm:"column:name"`
	Method string `gorm:"column:method"` // 轉入方法
}

func (BankDepositCategoryType) TableName() string {
	return "bank_deposit_category_type"
}
