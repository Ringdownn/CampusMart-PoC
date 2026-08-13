package constdef

const (
	// SearchDatabase 和 SearchCollection 沿用原 search-engine 的命名空间。
	SearchDatabase   = "campusmart"
	SearchCollection = "goods"

	// IndexSource 是 index.update.<source> 这个 routing key 的后缀。
	IndexSource = "base"

	DefaultCurrent = 1
	DefaultSize    = 10
)
