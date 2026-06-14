package cache

import (
	"context"
	"fmt"
	"github.com/go-redis/redis/v8"
	"goChat/pkg/db"
)

const (
	seqPrefix         = "object_seq_" // 序列号前缀（用户消息序号、群消息序号等）
	SeqObjectTypeUser = 1             //用户的私聊消息序号
)

// 消息同步序列号
func getSeqKey(objectType int8, objectId uint) string {
	return fmt.Sprintf("%s%d_%d", seqPrefix, objectType, objectId)
}

// GetNextSeqId 获取用户的下一个 seq，消息同步序列号
func GetNextSeqId(objectType int8, objectId uint) (uint, error) {
	key := getSeqKey(objectType, objectId)
	result, err := db.RDB.Incr(context.Background(), key).Uint64()
	if err != nil {
		fmt.Println("[获取seq] 失败，err:", err)
		return 0, err
	}
	return uint(result), nil
}

// GetNextSeqIds 获取多个对象的下一个 seq，消息同步序列号
func GetNextSeqIds(objectType int8, objectIds []uint) ([]uint, error) {
	script := `
       local results = {}
       for i, key in ipairs(KEYS) do
           results[i] = redis.call('INCR', key)
       end
       return results
   `
	keys := make([]string, len(objectIds))
	for i, objectId := range objectIds {
		keys[i] = getSeqKey(objectType, objectId)
	}
	res, err := redis.NewScript(script).Run(context.Background(), db.RDB, keys).Result()
	if err != nil {
		fmt.Println("[获取seq] 失败，err:", err)
		return nil, err
	}
	results := make([]uint, len(objectIds))
	for i, v := range res.([]interface{}) {
		results[i] = uint(v.(int64))
	}
	return results, nil
}
