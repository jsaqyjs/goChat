package model

import "gorm.io/gorm"

type UID struct {
	gorm.Model
	BusinessID string `gorm:"not null;type:varchar(255);uniqueIndex:uk_business_id;comment:'业务id'" json:"business_id"`
	MaxID      uint   `gorm:"default:NULL;type:int;comment:'最大id'" json:"max_id"`
	Step       int    `gorm:"default:NULL;type:int;comment:'步长'" json:"step"`
}

func (u *UID) TableName() string {
	return "uid"
}
