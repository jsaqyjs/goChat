package dao

import (
	"goChat/cache"
	"goChat/model"
	"goChat/pkg/db"
	"gorm.io/gorm"
)

func CreateGroup(group *model.Group, ids []uint) error {
	return db.DB.Transaction(func(tx *gorm.DB) error {
		err := tx.Create(group).Error
		if err != nil {
			return err
		}
		groupUsers := make([]*model.GroupUser, 0, len(ids))
		for _, id := range ids {
			groupUsers = append(groupUsers, &model.GroupUser{
				GroupID: group.ID,
				UserID:  id,
			})
		}
		return tx.Create(groupUsers).Error
	})
}

// GetGroupUser 获取群成员
// 从缓存中获取，如果缓存中没有，获取后加入缓存
func GetGroupUser(groupId uint) ([]uint, error) {
	userIds, err := cache.GetGroupUserList(groupId)
	if err != nil {
		return nil, err
	}
	return userIds, nil
}
