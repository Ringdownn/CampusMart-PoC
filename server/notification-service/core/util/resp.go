package util

import (
	"campusmart/notification-service/kitex_gen/common"
	"campusmart/pkg/werror"
)

// GetBaseResp 按 err 是否为空返回成功或失败的 BaseResp。
func GetBaseResp(err error) *common.BaseResp {
	if err != nil {
		return ErrorBaseResp(err)
	}
	return SuccessBaseResp()
}

func ErrorBaseResp(err error) *common.BaseResp {
	e := werror.FromError(err)
	return &common.BaseResp{StatusCode: e.StatusCode(), StatusMessage: e.Message()}
}

func SuccessBaseResp() *common.BaseResp {
	return &common.BaseResp{
		StatusCode:    werror.Success.StatusCode(),
		StatusMessage: werror.Success.Message(),
	}
}
