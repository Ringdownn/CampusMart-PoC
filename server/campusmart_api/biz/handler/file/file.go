// Package file 提供媒体相关路由：/app/goods/file/** 的 multipart 上传
// 和 /app/files/** 的下载代理。
//
// 二进制内容通过 Kitex 的 binary 字段传给业务服务。下面的上传上限
// 与原 Spring multipart 配置一致（单文件 10MB、单请求 20MB），
// nginx 的 client_max_body_size 也是按这个配的。
package file

import (
	"context"
	"mime/multipart"
	"strings"

	"campusmart/campusmart_api/biz/rpc"
	"campusmart/campusmart_api/biz/util"
	"campusmart/campusmart_api/kitex_gen/goods"
	"campusmart/campusmart_api/kitex_gen/user"
	"campusmart/pkg/werror"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

// MaxFileSize 是单文件上传上限（10MB），与 spring.servlet.multipart 保持一致。
const MaxFileSize = 10 << 20

// readUpload 从请求里取出指定的表单文件并读成字节。
func readUpload(ctx *app.RequestContext, field string) (data []byte, filename, contentType string, err error) {
	fh, err := ctx.FormFile(field)
	if err != nil {
		return nil, "", "", werror.ParamsError.WithCustomMessage("missing form file: " + field)
	}
	if fh.Size > MaxFileSize {
		return nil, "", "", werror.ParamsError.WithCustomMessage("file too large")
	}

	f, err := fh.Open()
	if err != nil {
		return nil, "", "", werror.ServiceError.WrapError(err)
	}
	defer f.Close()

	buf := make([]byte, fh.Size)
	if _, err := readFull(f, buf); err != nil {
		return nil, "", "", werror.ServiceError.WrapError(err)
	}
	return buf, fh.Filename, fh.Header.Get("Content-Type"), nil
}

func readFull(f multipart.File, buf []byte) (int, error) {
	total := 0
	for total < len(buf) {
		n, err := f.Read(buf[total:])
		total += n
		if err != nil {
			if total == len(buf) || n == 0 {
				return total, nil
			}
			return total, err
		}
	}
	return total, nil
}

// UploadGoodsPicture 处理 POST /app/goods/file/uploadGoodsPicture。
// 表单字段是大写 G 的 GoodID，这是 Android 客户端现有的传法。
func UploadGoodsPicture(c context.Context, ctx *app.RequestContext) {
	goodID, err := formInt64(ctx, "GoodID")
	if err != nil {
		util.Fail(ctx, err)
		return
	}
	data, filename, contentType, err := readUpload(ctx, "file")
	if err != nil {
		util.Fail(ctx, err)
		return
	}

	resp, rpcErr := rpc.GoodsCli.UploadGoodsPicture(rpc.WithCaller(c, ctx), &goods.UploadGoodsPictureReq{
		GoodID:      goodID,
		File:        data,
		Filename:    filename,
		ContentType: contentType,
	})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetPublicURL())
}

// UploadAvatar 处理 POST /app/goods/file/uploadAvatar。
func UploadAvatar(c context.Context, ctx *app.RequestContext) {
	userID, err := formInt64(ctx, "userID")
	if err != nil {
		util.Fail(ctx, err)
		return
	}
	data, filename, contentType, err := readUpload(ctx, "file")
	if err != nil {
		util.Fail(ctx, err)
		return
	}

	resp, rpcErr := rpc.UserCli.UploadAvatar(rpc.WithCaller(c, ctx), &user.UploadAvatarReq{
		UserID:      userID,
		File:        data,
		Filename:    filename,
		ContentType: contentType,
	})
	if rpcErr != nil {
		util.Fail(ctx, werror.ServiceUnavailable.WrapError(rpcErr))
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		util.Fail(ctx, e)
		return
	}
	util.OK(ctx, resp.GetPublicURL())
}

// Serve 处理 GET /app/files/*objectName，直接写原始字节而不套 Result 信封，
// 因为客户端把这些 URL 直接当图片地址用。
func Serve(c context.Context, ctx *app.RequestContext) {
	objectName := strings.TrimPrefix(ctx.Param("objectName"), "/")
	if objectName == "" {
		ctx.AbortWithStatus(consts.StatusNotFound)
		return
	}

	resp, err := rpc.GoodsCli.GetFile(rpc.WithCaller(c, ctx), &goods.GetFileReq{ObjectName: objectName})
	if err != nil {
		ctx.AbortWithStatus(consts.StatusNotFound)
		return
	}
	if e := werror.GetErrorFromBaseResp(resp.GetBase()); e != nil {
		ctx.AbortWithStatus(consts.StatusNotFound)
		return
	}

	contentType := resp.GetContentType()
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	ctx.Response.Header.Set("Cache-Control", "public, max-age=86400")
	ctx.Data(consts.StatusOK, contentType, resp.GetData())
}

func formInt64(ctx *app.RequestContext, field string) (int64, error) {
	raw := strings.TrimSpace(ctx.PostForm(field))
	if raw == "" {
		return 0, werror.ParamsError.WithCustomMessage("missing form field: " + field)
	}
	var v int64
	for _, ch := range raw {
		if ch < '0' || ch > '9' {
			return 0, werror.ParamsError.WithCustomMessage("invalid form field: " + field)
		}
		v = v*10 + int64(ch-'0')
	}
	return v, nil
}
