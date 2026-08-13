package service

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"campusmart/pkg/config"
	"campusmart/pkg/logs"
	pkgredis "campusmart/pkg/redis"
	"campusmart/pkg/werror"
	"campusmart/user-service/core/client"
	"campusmart/user-service/core/constdef"
)

// SendVerifyCode 生成数字验证码，发短信并以 app:login:{phone} 为 key
// 在 Redis 缓存 10 分钟，60 秒内重复请求会被拒绝。
func SendVerifyCode(ctx context.Context, phone string) error {
	if phone == "" {
		return werror.AppLoginPhoneEmpty
	}

	canResend, err := pkgredis.CanResend(ctx, client.Redis(), phone)
	if err != nil {
		logs.CtxError(ctx, "[SendVerifyCode] redis ttl failed, phone=%s, err=%v", phone, err)
		return werror.ServiceError.WithCustomMessage(err.Error())
	}
	if !canResend {
		return werror.AppSendSMSTooOften
	}

	code := randomNumericCode(constdef.VerifyCodeLen)
	if err := sendSMS(ctx, phone, code); err != nil {
		return err
	}
	if err := pkgredis.SetCode(ctx, client.Redis(), phone, code); err != nil {
		logs.CtxError(ctx, "[SendVerifyCode] cache code failed, phone=%s, err=%v", phone, err)
		return werror.ServiceError.WithCustomMessage(err.Error())
	}
	return nil
}

// VerifyCode 校验缓存的验证码，过期和不匹配沿用原有错误码。
func VerifyCode(ctx context.Context, phone, code string) error {
	if code == "" {
		return werror.AppLoginCodeEmpty
	}
	cached, err := pkgredis.GetCode(ctx, client.Redis(), phone)
	if err != nil || cached == "" {
		return werror.AppLoginCodeExpired
	}
	if cached != code {
		return werror.AppLoginCodeError
	}
	return nil
}

// sendSMS 调用阿里云 DYPNS 的 SendSmsVerifyCode 接口。
// 本地环境可以不配密钥，此时的失败方式与原 Java 服务一致。
func sendSMS(ctx context.Context, phone, code string) error {
	accessKeyID := config.Env("ALIBABA_CLOUD_ACCESS_KEY_ID", "")
	accessKeySecret := config.Env("ALIBABA_CLOUD_ACCESS_KEY_SECRET", "")
	if accessKeyID == "" || accessKeySecret == "" {
		logs.CtxError(ctx, "[sendSMS] aliyun sms credentials missing")
		return werror.ServiceError
	}

	endpoint := config.Env("ALIYUN_SMS_ENDPOINT", "dypnsapi.aliyuncs.com")
	signName := config.Env("ALIYUN_SMS_SIGN_NAME", "")
	templateCode := config.Env("ALIYUN_SMS_TEMPLATE_CODE", "")
	templateParam := fmt.Sprintf(`{"code":"%s","min":"10"}`, code)

	if err := sendSmsVerifyCode(ctx, smsRequest{
		AccessKeyID:     accessKeyID,
		AccessKeySecret: accessKeySecret,
		Endpoint:        endpoint,
		SignName:        signName,
		TemplateCode:    templateCode,
		PhoneNumber:     phone,
		TemplateParam:   templateParam,
	}); err != nil {
		logs.CtxError(ctx, "[sendSMS] send failed, phone=%s, err=%v", phone, err)
		return werror.ServiceError.WithCustomMessage(err.Error())
	}
	return nil
}

func randomNumericCode(length int) string {
	src := rand.New(rand.NewSource(time.Now().UnixNano()))
	out := make([]byte, 0, length)
	for i := 0; i < length; i++ {
		out = append(out, byte('0'+src.Intn(10)))
	}
	return string(out)
}

// RandomNickname 生成 "User" + 5 位随机数字的昵称，与历史规则一致。
func RandomNickname() string {
	return constdef.NicknamePrefix + randomNumericCode(constdef.NicknameRandomLen)
}

func formatPhone(phone int64) string {
	if phone == 0 {
		return ""
	}
	return strconv.FormatInt(phone, 10)
}
