package service

import "goChat/cache"

func GetUserNextSeq(userId uint) (uint, error) {
	return cache.GetNextSeqId(cache.SeqObjectTypeUser, userId)
}
func GetUserNextSeqBatch(userIds []uint) ([]uint, error) {
	return cache.GetNextSeqIds(cache.SeqObjectTypeUser, userIds)
}
