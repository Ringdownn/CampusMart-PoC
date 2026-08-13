package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

// smsRequest 承载一次阿里云 DYPNS SendSmsVerifyCode 调用所需的全部参数。
type smsRequest struct {
	AccessKeyID     string
	AccessKeySecret string
	Endpoint        string
	SignName        string
	TemplateCode    string
	PhoneNumber     string
	TemplateParam   string
}

// sendSmsVerifyCode 按阿里云 RPC 风格签名并发起 GET 请求。
// 原 Java 服务用的是官方 SDK；这里直接实现签名算法（逻辑简单且稳定），
// 避免为此引入整个 SDK。
func sendSmsVerifyCode(ctx context.Context, req smsRequest) error {
	params := map[string]string{
		"Action":           "SendSmsVerifyCode",
		"Version":          "2017-05-25",
		"Format":           "JSON",
		"SignatureMethod":  "HMAC-SHA1",
		"SignatureVersion": "1.0",
		"SignatureNonce":   uuid.NewString(),
		"Timestamp":        time.Now().UTC().Format("2006-01-02T15:04:05Z"),
		"AccessKeyId":      req.AccessKeyID,
		"PhoneNumber":      req.PhoneNumber,
		"SignName":         req.SignName,
		"TemplateCode":     req.TemplateCode,
		"TemplateParam":    req.TemplateParam,
	}

	query := canonicalQuery(params)
	signature := sign("GET", query, req.AccessKeySecret)
	endpoint := req.Endpoint
	if !strings.HasPrefix(endpoint, "http://") && !strings.HasPrefix(endpoint, "https://") {
		endpoint = "https://" + endpoint
	}
	target := fmt.Sprintf("%s/?%s&Signature=%s", endpoint, query, percentEncode(signature))

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("aliyun sms http %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Code    string `json:"Code"`
		Message string `json:"Message"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("aliyun sms decode: %w", err)
	}
	if result.Code != "" && result.Code != "OK" {
		return fmt.Errorf("aliyun sms %s: %s", result.Code, result.Message)
	}
	return nil
}

func canonicalQuery(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, percentEncode(k)+"="+percentEncode(params[k]))
	}
	return strings.Join(parts, "&")
}

func sign(method, canonicalizedQuery, secret string) string {
	stringToSign := method + "&" + percentEncode("/") + "&" + percentEncode(canonicalizedQuery)
	mac := hmac.New(sha1.New, []byte(secret+"&"))
	mac.Write([]byte(stringToSign))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// percentEncode 按阿里云的 RFC3986 变体做 URL 编码。
func percentEncode(s string) string {
	encoded := url.QueryEscape(s)
	encoded = strings.ReplaceAll(encoded, "+", "%20")
	encoded = strings.ReplaceAll(encoded, "*", "%2A")
	encoded = strings.ReplaceAll(encoded, "%7E", "~")
	return encoded
}
