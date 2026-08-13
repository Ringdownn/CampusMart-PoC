// Package werror 提供带错误码的类型化错误，接口形态对齐
// code.byted.org/tikcast/werror，让服务代码的写法和参考项目保持一致。
//
// 上游那个包在这里用不了：它依赖十余个 code.byted.org 内网模块，
// 且码表由字节内部错误码平台生成、文案在运行时远程拉取。
// CampusMart 自己持有码值和中文文案，所以码表放在 codes.go 里本地定义。
package werror

import (
	"errors"
	"fmt"
)

// Error 对齐 werror.Error 接口，去掉了只有配合内部错误码平台才有意义的
// i18n 与打点相关方法。
type Error interface {
	StatusCode() int32
	Message() string
	Error() string
	Stable() bool
	GetInnerError() error

	WithCustomMessage(string) Error
	WrapError(error) Error

	// Is 按状态码比较。参数是 error 而非 Error，这样标准库的
	// errors.Is 也能正常工作：errors.Is(err, werror.OrderNotFound)。
	Is(error) bool
}

type campusMartError struct {
	statusCode int32
	message    string
	stable     bool
	err        error
}

func (e *campusMartError) StatusCode() int32 { return e.statusCode }
func (e *campusMartError) Message() string   { return e.message }
func (e *campusMartError) Stable() bool      { return e.stable }
func (e *campusMartError) GetInnerError() error {
	return e.err
}

func (e *campusMartError) Error() string {
	if e.err != nil {
		return fmt.Sprintf("status=%d message=%s inner_err=%s", e.statusCode, e.message, e.err)
	}
	return fmt.Sprintf("status=%d message=%s", e.statusCode, e.message)
}

// Is 只比较状态码，与上游语义一致。非 werror 类型一律不匹配。
func (e *campusMartError) Is(target error) bool {
	if target == nil {
		return false
	}
	t, ok := target.(Error)
	if !ok {
		return false
	}
	return e.statusCode == t.StatusCode()
}

func (e *campusMartError) clone() *campusMartError {
	return &campusMartError{
		statusCode: e.statusCode,
		message:    e.message,
		stable:     e.stable,
		err:        e.err,
	}
}

func (e *campusMartError) WithCustomMessage(message string) Error {
	c := e.clone()
	c.message = message
	return c
}

// WrapError 挂上底层原因，不改变状态码。
func (e *campusMartError) WrapError(err error) Error {
	c := e.clone()
	c.err = err
	return c
}

// errorMap 是所有已声明错误码的注册表，供 GetErrorFromStatus 反查。
var errorMap = map[int32]*campusMartError{}

type option func(*campusMartError)

// stable 标记为可预期的错误（不值得告警）。
func stable(e *campusMartError) { e.stable = true }

// buildError 登记一个错误码。和上游一样，重复码值直接 panic，
// 避免两个业务域悄悄共用同一个码。
func buildError(statusCode int32, message string, opts ...option) Error {
	if _, exists := errorMap[statusCode]; exists {
		panic(fmt.Sprintf("duplicated error code definition. status=%d", statusCode))
	}
	e := &campusMartError{statusCode: statusCode, message: message}
	for _, opt := range opts {
		opt(e)
	}
	errorMap[statusCode] = e
	return e
}

// New 构造一个不登记进码表的临时错误，用于承接下游传上来的动态码。
// 固定含义的错误请在 codes.go 里声明。
func New(statusCode int32, message string) Error {
	return &campusMartError{statusCode: statusCode, message: message}
}

// GetErrorFromStatus 由状态码反查已声明的错误，
// 本服务不认识的码统一归到 UnknownError。
func GetErrorFromStatus(statusCode int32) Error {
	if e, ok := errorMap[statusCode]; ok {
		return e
	}
	return UnknownError
}

// FromError 把任意 error 归一成 Error，nil 仍返回 nil。
func FromError(err error) Error {
	if err == nil {
		return nil
	}
	var e Error
	if errors.As(err, &e) {
		return e
	}
	return ServiceError.WrapError(err).WithCustomMessage(ServiceError.Message())
}
