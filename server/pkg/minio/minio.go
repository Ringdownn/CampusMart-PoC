package minio

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"
	"time"

	"campusmart/pkg/config"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Client struct {
	cli    *minio.Client
	bucket string
}

func New(cfg config.MinioConfig) (*Client, error) {
	endpoint := strings.TrimPrefix(strings.TrimPrefix(cfg.Endpoint, "https://"), "http://")
	secure := cfg.UseSSL || strings.HasPrefix(cfg.Endpoint, "https://")
	cli, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: secure,
	})
	if err != nil {
		return nil, err
	}

	c := &Client{cli: cli, bucket: cfg.Bucket}
	ctx := context.Background()
	exists, err := cli.BucketExists(ctx, cfg.Bucket)
	if err != nil {
		return nil, err
	}
	if !exists {
		if err := cli.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, err
		}
	}
	return c, nil
}

func (c *Client) Bucket() string {
	return c.bucket
}

// Upload 按 "<yyyyMMdd>/<uuid>-<filename>" 命名存储对象并返回对象名，
// 与原 PictureServiceImpl 的命名规则保持一致。
func (c *Client) Upload(ctx context.Context, filename string, data []byte, contentType string) (string, error) {
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	objectName := path.Join(time.Now().Format("20060102"), uuid.NewString()+"-"+filename)
	_, err := c.cli.PutObject(ctx, c.bucket, objectName, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", err
	}
	return objectName, nil
}

// Get 返回对象内容及其 Content-Type。
func (c *Client) Get(ctx context.Context, objectName string) ([]byte, string, error) {
	obj, err := c.cli.GetObject(ctx, c.bucket, objectName, minio.GetObjectOptions{})
	if err != nil {
		return nil, "", err
	}
	defer obj.Close()

	info, err := obj.Stat()
	if err != nil {
		return nil, "", err
	}
	data, err := io.ReadAll(obj)
	if err != nil {
		return nil, "", err
	}
	return data, info.ContentType, nil
}

// PublicURL 复刻 Java 版 MediaUrlBuilder：逐段做 URL 编码但保留斜杠，
// 已经是绝对 URL 的原样返回。
func PublicURL(publicBaseURL, objectName string) string {
	if objectName == "" {
		return objectName
	}
	if strings.HasPrefix(objectName, "http://") || strings.HasPrefix(objectName, "https://") {
		return objectName
	}
	p := "/app/files/" + EncodeObjectName(objectName)
	if publicBaseURL == "" {
		return p
	}
	return strings.TrimRight(publicBaseURL, "/") + p
}

func EncodeObjectName(objectName string) string {
	segments := strings.Split(strings.TrimLeft(objectName, "/"), "/")
	for i, s := range segments {
		segments[i] = url.PathEscape(s)
	}
	return strings.Join(segments, "/")
}

// DecodeObjectName 是 EncodeObjectName 的逆操作，并拦截路径穿越。
func DecodeObjectName(raw string) (string, error) {
	segments := strings.Split(strings.TrimLeft(raw, "/"), "/")
	for i, s := range segments {
		decoded, err := url.PathUnescape(s)
		if err != nil {
			return "", err
		}
		segments[i] = decoded
	}
	name := strings.Join(segments, "/")
	if name == "" || strings.Contains(name, "..") {
		return "", fmt.Errorf("invalid object name")
	}
	return name, nil
}
