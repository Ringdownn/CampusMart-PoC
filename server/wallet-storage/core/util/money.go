package util

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"campusmart/pkg/werror"
)

// AmountToCents 把 "12.34" 这样的字符串解析成整数分。
// 内部一律用分表示金额，避免余额走浮点运算。
func AmountToCents(amount string) (int64, error) {
	amount = strings.TrimSpace(amount)
	if amount == "" {
		return 0, werror.WithdrawAmountInvalid
	}
	parts := strings.SplitN(amount, ".", 2)
	yuan, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || yuan < 0 {
		return 0, werror.WithdrawAmountInvalid
	}
	cents := int64(0)
	if len(parts) == 2 {
		decimal := parts[1]
		if len(decimal) > 2 {
			return 0, werror.WithdrawAmountInvalid
		}
		if len(decimal) == 1 {
			decimal += "0"
		}
		if decimal != "" {
			cents, err = strconv.ParseInt(decimal, 10, 64)
			if err != nil || cents < 0 {
				return 0, werror.WithdrawAmountInvalid
			}
		}
	}
	return yuan*100 + cents, nil
}

func CentsToAmount(cents int64) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}

func NewFlowNo(prefix string) string {
	now := time.Now()
	return prefix + now.Format("20060102150405") + strconv.FormatInt(now.UnixNano()%1_000_000, 10)
}
