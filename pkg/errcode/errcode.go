package errcode

// 系统级错误
const (
	Success         = 0
	ErrInternal     = -1 // 系统内部错误
	ErrParam        = -2 // 参数错误
	ErrUnauthorized = -3 // 未授权
	ErrRateLimit    = -4 // 请求过于频繁
	ErrForbidden    = -5 // 无权限访问
)

// 订单域 1000 ~ 1999
const (
	ErrOrderCreate   = 1001 // 订单创建失败
	ErrOrderNotFound = 1002 // 订单不存在
	ErrOrderStatus   = 1003 // 订单状态不允许此操作
	ErrOrderEmpty    = 1004 // 订单商品为空
)

// 商品域 2000 ~ 2999
const (
	ErrProductCreate   = 2001 // 商品创建失败
	ErrProductNotFound = 2002 // 商品不存在
	ErrProductUpdate   = 2003 // 商品更新失败
	ErrProductDelete   = 2004 // 商品删除失败
)

// 库存域 3000 ~ 3999
const (
	ErrStockInsufficient = 3001 // 库存不足
	ErrStockNotFound     = 3002 // SKU 不存在
	ErrStockUpdate       = 3003 // 库存更新失败
)

// 打印域 4000 ~ 4999
const (
	ErrPrintCreate  = 4001 // 打印任务创建失败
	ErrPrintExecute = 4002 // 打印执行失败
	ErrPrintRetry   = 4003 // 打印重试失败
)

// 商户域 5000 ~ 5999
const (
	ErrShopCreate    = 5001 // 商户创建失败
	ErrShopNotFound  = 5002 // 商户不存在
	ErrShopExists    = 5003 // 商户已存在
	ErrShopLogin     = 5004 // 登录失败（用户名或密码错误）
	ErrShopDisabled  = 5005 // 商户已禁用
)

// 认证域 6000 ~ 6999
const (
	ErrAuthTokenGenerate = 6001 // Token 生成失败
	ErrAuthTokenInvalid  = 6002 // Token 无效
	ErrAuthTokenExpired  = 6003 // Token 已过期
)

// Msg 返回错误码对应的消息
func Msg(code int) string {
	if msg, ok := msgMap[code]; ok {
		return msg
	}
	return "未知错误"
}

var msgMap = map[int]string{
	Success:         "success",
	ErrInternal:     "系统内部错误",
	ErrParam:        "参数错误",
	ErrUnauthorized: "未授权",
	ErrRateLimit:    "请求过于频繁，请稍后再试",
	ErrForbidden:    "无权限访问",

	ErrOrderCreate:   "订单创建失败",
	ErrOrderNotFound: "订单不存在",
	ErrOrderStatus:   "订单状态不允许此操作",
	ErrOrderEmpty:    "订单商品不能为空",

	ErrProductCreate:   "商品创建失败",
	ErrProductNotFound: "商品不存在",
	ErrProductUpdate:   "商品更新失败",
	ErrProductDelete:   "商品删除失败",

	ErrStockInsufficient: "库存不足",
	ErrStockNotFound:     "商品库存不存在",
	ErrStockUpdate:       "库存更新失败",

	ErrPrintCreate:  "打印任务创建失败",
	ErrPrintExecute: "打印执行失败",
	ErrPrintRetry:   "打印重试失败",

	ErrShopCreate:   "商户创建失败",
	ErrShopNotFound: "商户不存在",
	ErrShopExists:   "商户名已存在",
	ErrShopLogin:    "用户名或密码错误",
	ErrShopDisabled: "商户已禁用",

	ErrAuthTokenGenerate: "Token 生成失败",
	ErrAuthTokenInvalid:  "Token 无效",
	ErrAuthTokenExpired:  "Token 已过期",
}
