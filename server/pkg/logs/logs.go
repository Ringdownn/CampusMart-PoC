// Package logs 是基于 kitex klog 的一层带 context 的日志门面，
// 接口形态对齐各服务惯用的 code.byted.org/gopkg/logs。
package logs

import (
	"context"

	"github.com/cloudwego/kitex/pkg/klog"
)

func Debug(format string, v ...interface{}) { klog.Debugf(format, v...) }
func Info(format string, v ...interface{})  { klog.Infof(format, v...) }
func Warn(format string, v ...interface{})  { klog.Warnf(format, v...) }
func Error(format string, v ...interface{}) { klog.Errorf(format, v...) }

func CtxDebug(ctx context.Context, format string, v ...interface{}) {
	klog.CtxDebugf(ctx, format, v...)
}

func CtxInfo(ctx context.Context, format string, v ...interface{}) {
	klog.CtxInfof(ctx, format, v...)
}

func CtxWarn(ctx context.Context, format string, v ...interface{}) {
	klog.CtxWarnf(ctx, format, v...)
}

func CtxError(ctx context.Context, format string, v ...interface{}) {
	klog.CtxErrorf(ctx, format, v...)
}

func SetLevel(level string) {
	switch level {
	case "debug":
		klog.SetLevel(klog.LevelDebug)
	case "info":
		klog.SetLevel(klog.LevelInfo)
	case "warn":
		klog.SetLevel(klog.LevelWarn)
	case "error":
		klog.SetLevel(klog.LevelError)
	default:
		klog.SetLevel(klog.LevelInfo)
	}
}
