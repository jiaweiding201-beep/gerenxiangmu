// Package constant 集中管理全局业务状态码、Gin Context 键名、默认分类以及订单状态枚举。
package constant

// 统一业务响应状态码（对应 pkg.Response.Code 字段）。
const (
	CodeSuccess      = 0   // 业务请求成功
	CodeBadRequest   = 400 // 客户端参数校验失败或常规业务校验不通过
	CodeUnauthorized = 401 // 未携带 Token、Token 过期、或 V4 Redis 在线态已被踢出/主动退出
	CodeForbidden    = 403 // 已登录但无权操作目标资源（例如尝试修改/删除他人私房菜或默认招牌菜）
	CodeTooMany      = 429 // V4 触发 Redis+Lua IP 限流阈值，提示稍后重试
	CodeServerError  = 500 // 服务端内部异常（如数据库或 Redis 故障）
)

// Gin Context 中透传当前登录用户信息的键名（由 JWTAuth / OptionalJWTAuth 中间件写入）。
const (
	CtxUserIDKey   = "user_id"  // 存储当前用户主键 ID（uint 类型）
	CtxUsernameKey = "username" // 存储当前用户账号名（string 类型）
)

// 菜品业务默认常量。
const (
	DefaultCategory = "主食套餐饭" // 用户新增私房菜未选分类时的兜底分类名称
)

// V2 订单状态机枚举值（仅支持 pending -> completed 或 pending -> cancelled 单向流转）。
const (
	OrderStatusPending   = "pending"   // 待制作（订单创建后的初始状态）
	OrderStatusCompleted = "completed" // 已完成（终态，不可再修改）
	OrderStatusCancelled = "cancelled" // 已取消（终态，不可再修改）
)
