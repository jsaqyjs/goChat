package model

import (
	"gorm.io/gorm"
)

type Group struct {
	gorm.Model
	Name    string `gorm:"not null;type:char(255);comment:'群组名称'" json:"name"`
	OwnerID uint   `gorm:"not null;type:int;comment:'群主id'" json:"owner_id"`
}

func (*Group) TableName() string {
	return "group"
}
