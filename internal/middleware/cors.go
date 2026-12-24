// Package middleware 定义挂接在 Gin 路由上的横切中间件。
package middleware

import (
	"net/http" // 引入 HTTP 状态码与方法常量
	"strings"  // 引入字符串包，判断本地开发源前缀

	"github.com/gin-gonic/gin" // 引入 Gin Web 框架
)

// CORS 返回带域名白名单校验的跨域中间件（V6 安全升级，替代原来无条件放行的 "*"）。
// 规则：
// 1. 若配置了 allowedOrigins 白名单，则严格比对请求 Origin 是否在白名单内；
// 2. 若未配置白名单，仅默认放行本机 localhost / 127.0.0.1 调试源，防止生产站点被任意第三方网站跨站调用。
func CORS(allowedOrigins []string) gin.HandlerFunc {
	allowSet := make(map[string]bool, len(allowedOrigins)) // 预先将白名单切片转为 O(1) 查询的哈希集合
	for _, o := range allowedOrigins {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			allowSet[trimmed] = true
		}
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin") // 读取浏览器自动附带的来源站点（同源请求通常不带 Origin）
		if origin != "" && isOriginAllowed(origin, allowSet) {
			c.Header("Access-Control-Allow-Origin", origin)                                  // 精确回显命中的合法来源，而不是通配符 "*"
			c.Header("Vary", "Origin")                                                       // 告知代理与浏览器按 Origin 分别缓存响应，防止缓存污染
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS") // 允许的 RESTful 方法
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")  // 允许的请求头
			c.Header("Access-Control-Max-Age", "600")                                        // 预检请求（OPTIONS）缓存 10 分钟，减少多余握手
		}

		if c.Request.Method == http.MethodOptions { // 浏览器跨域预检请求直接返回 204 空响应
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next() // 非预检请求继续交由业务路由处理
	}
}

// isOriginAllowed 判断请求来源是否命中显式白名单或本机调试白名单。
func isOriginAllowed(origin string, allowSet map[string]bool) bool {
	if len(allowSet) > 0 { // 生产显式配置了白名单时，仅认白名单（支持显式配置 "*"）
		return allowSet[origin] || allowSet["*"]
	}
	// 未配置白名单时，仅默认允许本地回环地址跨端口调试
	return strings.HasPrefix(origin, "http://localhost") ||
		strings.HasPrefix(origin, "http://127.0.0.1") ||
		strings.HasPrefix(origin, "https://localhost")
}
