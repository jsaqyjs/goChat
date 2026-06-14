package util

import "strconv"

// Uint64ToStr uint64 -> str
func UintToStr(num uint) string {
	return strconv.FormatUint(uint64(num), 10)
}

// StrToUint64 str -> uint64
func StrToUint1(str string) uint {
	i, _ := strconv.ParseUint(str, 10, 64)
	return uint(i)
}
