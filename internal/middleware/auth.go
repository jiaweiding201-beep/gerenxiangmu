// Package middleware 定义挂接在 Gin 路由上的横切中间件（CORS 跨域、V4 双校验鉴权、V4 Lua 限流）。
package middleware

import (
	"fmt"     // 引入格式化包，拼接用户在 Redis 中的在线态 Key
	"strings" // 引入字符串包，按空格拆分 "Bearer <token>" 请求头

	"gerenxiangmu/internal/constant" // 引入 401 状态码与 Gin Context Key 常量
	"gerenxiangmu/internal/pkg"      // 引入 JWT 解析工具与统一失败响应方法

	"github.com/gin-gonic/gin"     // 引入 Gin 框架上下文类型
	"github.com/redis/go-redis/v9" // 引入 Redis 客户端，用于 V4 在线态二次校验
)

// loginRedisKeyFmt 为 V4 用户登录在线态在 Redis 中的 Key 模板（Value 存储当前唯一有效的最新 JWT）。
const loginRedisKeyFmt = "kitchen:login:%d"

// extractBearerToken 从 HTTP 请求头 Authorization 中提取 Bearer 令牌字符串。
// 期望格式：Authorization: Bearer eyJhbGciOi...；格式不符或未携带时返回空字符串。
func extractBearerToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization") // 读取标准鉴权请求头
	if authHeader == "" {
		return "" // 未携带 Authorization 头，直接返回空
	}
	parts := strings.SplitN(authHeader, " ", 2) // 最多按第一个空格拆分为两段：[方案名, 令牌内容]
	if len(parts) != 2 || parts[0] != "Bearer" {
		return "" // 必须是标准 "Bearer <token>" 格式，否则视为无效
	}
	return parts[1] // 返回纯 JWT 字符串
}

// isTokenOnline 校验传入的 JWT 是否与 Redis 中保存的该用户当前有效令牌完全一致（V4 双校验核心）。
// 为什么需要这一步？纯 JWT 是无状态的，一旦签发在过期前无法作废；引入 Redis 在线态后：
// 1. 用户主动 Logout 时删除该 Key -> 旧 Token 立刻失效（真退出下线）；
// 2. 用户在新设备重新 Login 时覆盖该 Key -> 旧设备 Token 与 Redis 不一致而失效（单点互踢登录）。
func isTokenOnline(c *gin.Context, rdb *redis.Client, userID uint, tokenStr string) bool {
	if rdb == nil { // 防御性处理：若未注入 Redis 客户端则仅依赖 JWT 自身校验
		return true
	}
	redisKey := fmt.Sprintf(loginRedisKeyFmt, userID)                     // 构造在线态 Key，如 kitchen:login:1
	savedToken, err := rdb.Get(c.Request.Context(), redisKey).Result()    // 查询 Redis 中该用户最近一次登录写入的有效 Token
	return err == nil && savedToken == tokenStr                           // 必须 Key 存在且字符串逐字相等，才判定为有效在线态
}

// JWTAuth 强制鉴权中间件（V4 升级版：JWT 签名过期校验 + Redis 在线态双校验）。
// 挂接在需要登录后才能操作的路由组上（如新增/编辑/删除菜品、点赞、下单、退出登录）。
func JWTAuth(jwtSecret string, rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 第一步：从请求头提取 Bearer Token
		tokenStr := extractBearerToken(c)
		if tokenStr == "" {
			pkg.Fail(c, constant.CodeUnauthorized, "请先登录后再操作") // 未登录直接返回 401
			c.Abort()                                            // 终止后续中间件与 Handler 执行
			return
		}

		// 第二步：第一重校验 —— 验证 JWT 签名是否合法以及是否超过有效期
		claims, err := pkg.ParseToken(tokenStr, jwtSecret)
		if err != nil {
			pkg.Fail(c, constant.CodeUnauthorized, "登录状态已失效，请重新登录")
			c.Abort()
			return
		}

		// 第三步：第二重校验（V4 核心）—— 核对 Redis 在线态，拦截图谋复用的已退出/被顶号 Token
		if !isTokenOnline(c, rdb, claims.UserID, tokenStr) {
			pkg.Fail(c, constant.CodeUnauthorized, "登录已退出或在其他设备登录，请重新登录")
			c.Abort()
			return
		}

		// 第四步：双校验全部通过，将解析出的用户身份注入 Gin Context，供下游 Controller 随时读取
		c.Set(constant.CtxUserIDKey, claims.UserID)     // 注入 user_id（uint）
		c.Set(constant.CtxUsernameKey, claims.Username) // 注入 username（string）
		c.Next()                                        // 放行进入下一个中间件或业务控制器
	}
}

// OptionalJWTAuth 可选鉴权中间件（用于 GET /api/v1/dishes 这类“游客可看默认菜、登录用户还能看私房菜和点赞态”的接口）。
// 无论是否携带 Token 或 Token 是否失效，都会放行；只有双校验全部通过时才会注入用户身份。
func OptionalJWTAuth(jwtSecret string, rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := extractBearerToken(c) // 尝试提取请求头中的 Token
		if tokenStr != "" {               // 仅当客户端带了 Token 时尝试识别身份
			if claims, err := pkg.ParseToken(tokenStr, jwtSecret); err == nil { // 第一重校验：JWT 签名与有效期合法
				if isTokenOnline(c, rdb, claims.UserID, tokenStr) { // 第二重校验：Redis 在线态有效
					c.Set(constant.CtxUserIDKey, claims.UserID)     // 校验通过，注入登录用户 ID
					c.Set(constant.CtxUsernameKey, claims.Username) // 注入登录用户名
				}
			}
		}
		c.Next() // 不管是否登录，始终放行（游客模式下下游 c.GetUint 返回 0）
	}
}
