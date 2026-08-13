package constdef

// 每个新账号都会上传一份默认头像，保证客户端总有图可渲染，
// 对应原来 classpath 下的 default_avatar.jpeg。
const (
	DefaultAvatarFilename    = "default_avatar.jpeg"
	DefaultAvatarContentType = "image/jpeg"

	DefaultProfileSignature = "hello everyone"
	NicknamePrefix          = "User"
	NicknameRandomLen       = 5
	VerifyCodeLen           = 6
)
