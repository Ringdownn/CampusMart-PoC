package metainfo

import (
	"context"
	"strconv"

	"github.com/bytedance/gopkg/cloud/metainfo"
	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/pkg/transmeta"
	"github.com/cloudwego/kitex/server"
	"github.com/cloudwego/kitex/transport"
)

const (
	KeyUserID   = "USER_ID"
	KeyUserName = "USER_NAME"
)

func WithUser(ctx context.Context, userID int64, username string) context.Context {
	ctx = metainfo.WithPersistentValue(ctx, KeyUserID, strconv.FormatInt(userID, 10))
	ctx = metainfo.WithPersistentValue(ctx, KeyUserName, username)
	return ctx
}

func UserID(ctx context.Context) (int64, bool) {
	v, ok := metainfo.GetPersistentValue(ctx, KeyUserID)
	if !ok || v == "" {
		return 0, false
	}
	id, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}

func Username(ctx context.Context) string {
	v, _ := metainfo.GetPersistentValue(ctx, KeyUserName)
	return v
}

func ClientOptions() []client.Option {
	return []client.Option{
		client.WithMetaHandler(transmeta.ClientTTHeaderHandler),
		client.WithTransportProtocol(transport.TTHeader),
	}
}

func ServerOptions() []server.Option {
	return []server.Option{
		server.WithMetaHandler(transmeta.ServerTTHeaderHandler),
	}
}
