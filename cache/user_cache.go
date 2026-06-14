package cache

import (
	"context"
	"fmt"
	"goChat/pkg/db"
	"time"
)

const (
	userOnlinePrefix = "user_online_" // 用户在线状态设置
	ttl1D            = 24 * 60 * 60   // s  1天
)

func getUserKey(userId uint) string {
	return fmt.Sprintf("%s%d", userOnlinePrefix, userId)
}

// SetUserOnline 设置用户在线
func SetUserOnline(userId uint, addr string) error {
	key := getUserKey(userId)
	_, err := db.RDB.Set(context.Background(), key, addr, ttl1D*time.Second).Result()
	if err != nil {
		fmt.Println("[设置用户在线] 错误, err:", err)
		return err
	}
	return nil
}

// DelUserOnline 删除用户在线信息（存在即在线）
func DelUserOnline(userId uint) error {
	key := getUserKey(userId)
	_, err := db.RDB.Del(context.Background(), key).Result()
	if err != nil {
		fmt.Println("[删除用户在线] 错误, err:", err)
		return err
	}
	return nil
}
func GetUserOnline(userId uint) (string, error) {
	key := getUserKey(userId)
	addr, err := db.RDB.Get(context.Background(), key).Result()
	if err != nil {
		fmt.Println("[获取用户在线] 错误, err:", err)
		return "", err
	}
	return addr, nil
}
