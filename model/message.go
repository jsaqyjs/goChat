package model

import (
	"gorm.io/gorm"
	"time"
)

type Message struct {
	gorm.Model
	UserID      uint      `gorm:"not null;type:int;comment:'用户id，指接受者用户id'" json:"user_id"`
	SenderID    uint      `gorm:"not null;type:int;comment:'发送者用户id'"`
	SessionType int8      `gorm:"not null;type:int;comment:'聊天类型，群聊/单聊'" json:"session_type"`
	ReceiverId  uint      `gorm:"not null;type:int;comment:'接收者id，群聊id/用户id'" json:"receiver_id"`
	MessageType int8      `gorm:"not null;type:int;comment:'消息类型,语言、文字、图片'" json:"message_type"`
	Content     []byte    `gorm:"not null;comment:'消息内容'" json:"content"`
	Seq         uint      `gorm:"not null;type:int;comment:'消息序列号'" json:"seq"`
	SendTime    time.Time `gorm:"not null;type:datetime;default:CURRENT_TIMESTAMP;comment:'消息发送时间'" json:"send_time"`
}

func (*Message) TableName() string {
	return "message"
}
