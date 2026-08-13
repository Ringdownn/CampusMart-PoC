package service

import (
	"context"
	"embed"

	"campusmart/pkg/jwt"
	"campusmart/pkg/logs"
	pkgminio "campusmart/pkg/minio"
	"campusmart/pkg/werror"
	"campusmart/user-service/core/client"
	"campusmart/user-service/core/constdef"
	"campusmart/user-service/core/rpc"
	"campusmart/user-service/kitex_gen/common"
)

//go:embed assets/default_avatar.jpeg
var assets embed.FS

// Login 比对密码并签发 JWT。密码仍是明文直接比较，
// 与原 UserServiceImpl 的行为保持一致。
func Login(ctx context.Context, username, password string) (string, error) {
	user, err := rpc.GetUserByUsername(ctx, username)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", werror.AccountNotExist
	}
	if user.GetPassword() != password {
		return "", werror.AccountError
	}

	token, err := jwt.CreateToken(user.GetUserID(), user.GetUsername())
	if err != nil {
		logs.CtxError(ctx, "[Login] sign token failed, userID=%d, err=%v", user.GetUserID(), err)
		return "", werror.ServiceError.WithCustomMessage(err.Error())
	}
	return token, nil
}

// RegisterParam 对应原来的 RegisterVo 请求体。
type RegisterParam struct {
	Username   string
	Password   string
	Phone      int64
	SchoolName string
	StudentID  int64
	Code       string
}

// Register 校验短信验证码、拒绝重复用户名、上传默认头像到 MinIO，然后建用户记录。
func Register(ctx context.Context, p RegisterParam) error {
	if p.Phone == 0 {
		return werror.AppLoginPhoneEmpty
	}
	if p.Code == "" {
		return werror.AppLoginCodeEmpty
	}
	if err := VerifyCode(ctx, formatPhone(p.Phone), p.Code); err != nil {
		return err
	}

	existing, err := rpc.GetUserByUsername(ctx, p.Username)
	if err != nil {
		return err
	}
	if existing != nil {
		return werror.AccountExist
	}

	avatarObject, err := uploadDefaultAvatar(ctx)
	if err != nil {
		return err
	}

	user := &common.User{
		Username:         p.Username,
		Password:         p.Password,
		Phone:            p.Phone,
		SchoolName:       p.SchoolName,
		StudentID:        p.StudentID,
		Nickname:         RandomNickname(),
		ProfileSignature: constdef.DefaultProfileSignature,
		AvatarURL:        avatarObject,
	}
	userID, err := rpc.CreateUser(ctx, user)
	if err != nil {
		return err
	}
	logs.CtxInfo(ctx, "[Register] user registered, userID=%d, username=%s", userID, p.Username)
	return nil
}

func uploadDefaultAvatar(ctx context.Context) (string, error) {
	data, err := assets.ReadFile("assets/" + constdef.DefaultAvatarFilename)
	if err != nil {
		logs.CtxError(ctx, "[uploadDefaultAvatar] read embedded avatar failed, err=%v", err)
		return "", werror.ServiceError.WithCustomMessage(err.Error())
	}
	objectName, err := client.Minio().Upload(ctx, constdef.DefaultAvatarFilename, data, constdef.DefaultAvatarContentType)
	if err != nil {
		logs.CtxError(ctx, "[uploadDefaultAvatar] upload failed, err=%v", err)
		return "", werror.ServiceError.WithCustomMessage(err.Error())
	}
	return objectName, nil
}

// GetInfo 返回用户信息，并把头像重写成公网 URL，与 LoginController#getUserInfo 一致。
func GetInfo(ctx context.Context, userID int64) (*common.User, error) {
	user, err := rpc.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, werror.AccountNotExist
	}
	user.AvatarURL = pkgminio.PublicURL(client.PublicBaseURL(), user.GetAvatarURL())
	return user, nil
}

// UpdateUserInfo 做稀疏更新。用户 ID 一律取自鉴权上下文，
// 客户端无法借此修改别人的资料。
func UpdateUserInfo(ctx context.Context, userID int64, patch *common.User) error {
	if patch == nil {
		return werror.ParamsError
	}
	patch.UserID = userID
	return rpc.UpdateUser(ctx, patch)
}

// GetAvatar 返回存储的原始对象名而非公网 URL，保持 /app/user/avatar 的历史行为。
func GetAvatar(ctx context.Context, userID int64) (string, error) {
	user, err := rpc.GetUserByID(ctx, userID)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", werror.AccountNotExist
	}
	return user.GetAvatarURL(), nil
}

// UploadAvatar 把图片存进 MinIO，更新用户记录指向新对象，并返回公网 URL。
func UploadAvatar(ctx context.Context, userID int64, filename, contentType string, data []byte) (string, error) {
	if userID <= 0 || len(data) == 0 {
		return "", werror.ParamsError
	}
	objectName, err := client.Minio().Upload(ctx, filename, data, contentType)
	if err != nil {
		logs.CtxError(ctx, "[UploadAvatar] minio upload failed, userID=%d, err=%v", userID, err)
		return "", werror.ServiceError.WithCustomMessage(err.Error())
	}
	if err := rpc.UpdateUser(ctx, &common.User{UserID: userID, AvatarURL: objectName}); err != nil {
		return "", err
	}
	return pkgminio.PublicURL(client.PublicBaseURL(), objectName), nil
}

// MGetUserBrief 返回昵称和头像，供其他服务重建原先对 user 表的 SQL JOIN。
func MGetUserBrief(ctx context.Context, userIDs []int64) (map[int64]*common.UserBrief, error) {
	users, err := rpc.MGetUsers(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]*common.UserBrief, len(users))
	base := client.PublicBaseURL()
	for id, u := range users {
		out[id] = &common.UserBrief{
			UserID:    u.GetUserID(),
			Nickname:  u.GetNickname(),
			AvatarURL: pkgminio.PublicURL(base, u.GetAvatarURL()),
			Username:  u.GetUsername(),
		}
	}
	return out, nil
}
