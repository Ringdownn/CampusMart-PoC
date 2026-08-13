package util

import "math"

// TotalPages 复刻 MyBatis-Plus 的 IPage#getPages。
func TotalPages(total, size int64) int64 {
	if size <= 0 {
		return 0
	}
	return int64(math.Ceil(float64(total) / float64(size)))
}

// SearchIndexID 复刻 Java 版 buildSearchIndexId：
// Integer.toUnsignedLong(Long.hashCode(goodsId))，即 Long.hashCode 的无符号 32 位表示。
// 保持一致才能和已有索引以及 ai-tagging 写入的条目对得上。
func SearchIndexID(goodsID int64) int64 {
	hash := int32(goodsID ^ (goodsID >> 32))
	return int64(uint32(hash))
}
