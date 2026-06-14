package model

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Email    string `gorm:"not null;type:varchar(30);unique;comment:'邮箱'" json:"email"`
	Nickname string `gorm:"not null;type:varchar(20);comment:'昵称'" json:"nickname"`
	Password string `gorm:"not null;type:varchar(255);comment:'密码'" json:"password"`
}

func (*User) TableName() string {
	return "user"
}
