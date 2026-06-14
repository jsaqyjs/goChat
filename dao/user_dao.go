package dao

import (
	"goChat/model"
	"goChat/pkg/db"
)

func GetUserIdByIds(ids []uint) ([]uint, error) {
	var newIds []uint
	m := make(map[uint]struct{}, len(ids))
	for i := 0; i < len(ids); i += 1000 {
		var tmp []uint
		end := i + 1000
		if end > len(ids) {
			end = len(ids)
		}
		subIds := ids[i:end]
		err := db.DB.Model(&model.User{}).Where("id in (?)", subIds).Pluck("id", &tmp).Error
		if err != nil {
			return nil, err
		}
		for _, id := range tmp {
			m[id] = struct{}{}
		}
	}
	for id := range m {
		newIds = append(newIds, id)
	}
	return newIds, nil
}
