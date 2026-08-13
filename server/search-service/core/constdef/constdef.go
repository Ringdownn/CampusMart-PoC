package constdef

// DefaultDatabase 在调用方没传库名时兜底，
// 对应原先 base-service 固定传 "campusmart" 的行为。
const (
	DefaultDatabase = "campusmart"
	DefaultLimit    = 10
	DefaultPage     = 1
)
