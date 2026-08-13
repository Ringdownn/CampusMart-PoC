package werror

// IBaseResponse 由各服务生成的 common.BaseResp 天然满足。
type IBaseResponse interface {
	GetStatusCode() int32
	GetStatusMessage() string
}

// GetErrorFromBaseResp 把下游返回的 BaseResp 转成 Error，成功时返回 nil。
// 下游给了文案就用下游的，让原始提示能一路透传到客户端。
func GetErrorFromBaseResp(base IBaseResponse) Error {
	if base == nil {
		return ServiceUnavailable.WithCustomMessage("empty base resp")
	}
	code := base.GetStatusCode()
	if code == Success.StatusCode() {
		return nil
	}
	if msg := base.GetStatusMessage(); msg != "" {
		return GetErrorFromStatus(code).WithCustomMessage(msg)
	}
	return GetErrorFromStatus(code)
}

// CheckKiteXResponse 供 core/rpc 的封装函数使用：
// 把传输层错误和业务层 BaseResp 合并成一个 Error，
// 签名与上游 werror.CheckKiteXResponse 保持一致。
func CheckKiteXResponse(base IBaseResponse, err error) Error {
	if err != nil {
		return ServiceUnavailable.WrapError(err)
	}
	return GetErrorFromBaseResp(base)
}
