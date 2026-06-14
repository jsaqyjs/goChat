package model

import "gorm.io/gorm"

type GroupUser struct {
	gorm.Model
	GroupID uint `gorm:"not null;type:int;comment:'组id'" json:"group_id"`
	UserID  uint `gorm:"not null;type:int;comment:'用户id'" json:"user_id"`
}

func (*GroupUser) TableName() string {
	return "group_user"
}
