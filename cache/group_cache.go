package cache

import (
	"context"
	"fmt"
	"goChat/model"
	"goChat/pkg/db"
	"goChat/pkg/util"
	"time"
)

const (
	groupUserPrefix = "group_user_" // 群成员信息
	ttl2H           = 2 * 60 * 60   // 2h
)

func getGroupUserKey(groupId uint) string {
	return fmt.Sprintf("%s%d", groupUserPrefix, groupId)
}
func SetGroupUser(groupId uint, userIds []uint) error {
	if len(userIds) == 0 {
		// 可选：删除缓存中的 key
		key := getGroupUserKey(groupId)
		return db.RDB.Del(context.Background(), key).Err()
	}
	key := getGroupUserKey(groupId)
	values := make([]string, 0, len(userIds))
	for _, userId := range userIds {
		values = append(values, util.UintToStr(userId))
	}
	_, err := db.RDB.SAdd(context.Background(), key, values).Result()
	if err != nil {
		fmt.Println("[设置群成员信息] 错误,err:", err)
		return err
	}
	_, err = db.RDB.Expire(context.Background(), key, ttl2H*time.Second).Result()
	if err != nil {
		fmt.Println("[设置群成员信息] 过期时间设置错误,err:", err)
		return err
	}
	return nil
}

// GetGroupUserList 获取群成员
func GetGroupUserList(groupId uint) ([]uint, error) {
	key := getGroupUserKey(groupId)
	var ctx = context.Background()
	re, err := db.RDB.SMembers(ctx, key).Result()
	if err == nil && len(re) > 0 {
		// Redis 命中，直接返回
		userIds := make([]uint, 0, len(re))
		for _, v := range re {
			userIds = append(userIds, util.StrToUint1(v))
		}
		return userIds, nil
	}
	if err != nil {
		fmt.Println("[获取群成员信息] Redis读取失败，降级到数据库, err:", err)
	} else {
		fmt.Println("[获取群成员信息] 缓存为空，从数据库读取, groupId:", groupId)
	}

	var userIds []uint
	result := db.DB.Model(&model.GroupUser{}).
		Where("group_id = ?", groupId).
		Pluck("user_id", &userIds)
	if result.Error != nil {
		fmt.Println("[获取群成员信息] 数据库查询失败, err:", result.Error)
		return nil, result.Error
	}
	go SetGroupUser(groupId, userIds)
	return userIds, nil
}
