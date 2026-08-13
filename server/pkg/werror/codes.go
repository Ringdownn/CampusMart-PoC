package werror

// CampusMart 错误码表。200-602 段完全沿用原 Java ResultCodeEnum 的码值和文案，
// 保证 Android 客户端看到的数字和提示不变；6xx 段是新增的，
// 用于那些原先只返回裸 Go error 的业务域。
var (
	// 通用，来自 ResultCodeEnum。
	Success        = buildError(200, "成功", stable)
	Fail           = buildError(201, "失败", stable)
	ParamsError    = buildError(202, "参数不正确", stable)
	ServiceError   = buildError(203, "服务异常")
	DataError      = buildError(204, "数据异常")
	IllegalRequest = buildError(205, "非法请求", stable)
	RepeatSubmit   = buildError(206, "重复提交", stable)

	// 账号，来自 ResultCodeEnum 3xx。
	AccountExist    = buildError(301, "账号已存在", stable)
	CaptchaError    = buildError(302, "验证码错误", stable)
	CaptchaExpired  = buildError(303, "验证码已过期", stable)
	LoginAuth       = buildError(305, "未登陆", stable)
	AccountNotExist = buildError(306, "账号不存在", stable)
	AccountError    = buildError(307, "用户名或密码错误", stable)
	AccountDisabled = buildError(308, "该用户已被禁用", stable)
	AccessForbidden = buildError(309, "无访问权限", stable)

	// App 登录，来自 ResultCodeEnum 5xx。
	AppLoginAuth        = buildError(501, "未登陆", stable)
	AppLoginPhoneEmpty  = buildError(502, "手机号码为空", stable)
	AppLoginCodeEmpty   = buildError(503, "验证码为空", stable)
	AppSendSMSTooOften  = buildError(504, "验证法发送过于频繁", stable)
	AppLoginCodeExpired = buildError(505, "验证码已过期", stable)
	AppLoginCodeError   = buildError(506, "验证码错误", stable)
	AppAccountDisabled  = buildError(507, "该用户已被禁用", stable)

	// Token，来自 ResultCodeEnum 6xx。
	TokenExpired = buildError(601, "token过期", stable)
	TokenInvalid = buildError(602, "token非法", stable)

	// 商品。
	GoodsNotFound = buildError(610, "商品不存在", stable)

	// 交易。
	OrderNotFound       = buildError(620, "订单不存在", stable)
	OrderForbidden      = buildError(621, "无权操作该订单", stable)
	OrderNotCancelable  = buildError(622, "订单不可取消", stable)
	OrderNotSettleable  = buildError(623, "订单不可确认收货", stable)
	BuyOwnGoods         = buildError(624, "不能购买自己发布的商品", stable)
	GoodsAlreadyOrdered = buildError(625, "商品已被下单或售出", stable)

	// 支付。
	PaymentParamError    = buildError(630, "支付参数不正确", stable)
	PaymentNotFound      = buildError(631, "支付单不存在", stable)
	PaymentNotPayable    = buildError(632, "支付单不可支付", stable)
	PaymentForbidden     = buildError(633, "无权操作该支付单", stable)
	AlipayNotBound       = buildError(634, "请先绑定支付宝沙箱账户", stable)
	AlipayConfigError    = buildError(635, "支付宝沙箱配置不完整")
	AlipayUserIDRequired = buildError(636, "alipayUserId不能为空", stable)

	// 钱包。
	WithdrawAmountInvalid = buildError(640, "提现金额不正确", stable)
	InsufficientBalance   = buildError(641, "钱包余额不足", stable)

	// 基础设施。
	ServiceUnavailable = buildError(650, "下游服务不可用")
	UnknownError       = buildError(999, "未知错误")
)
