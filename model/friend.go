package model

import "gorm.io/gorm"

type Friend struct {
	gorm.Model
	UserID   uint `gorm:"not null;type:int;comment:'用户id'" json:"user_id"`
	FriendID uint `gorm:"not null;type:int;comment:'好友id'" json:"friend_id"`
}

func (*Friend) TableName() string {
	return "friend"
}
