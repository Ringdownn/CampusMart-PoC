package util

import "math"

// TotalPages 复刻 MyBatis-Plus 的 IPage#getPages，
// 保证 Android 客户端拿到的分页元数据不变。
func TotalPages(total, size int64) int64 {
	if size <= 0 {
		return 0
	}
	return int64(math.Ceil(float64(total) / float64(size)))
}
