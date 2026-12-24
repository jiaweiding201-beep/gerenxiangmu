// Package pkg 提供与具体业务无关的通用工具函数（JWT 签发解析、密码哈希、统一 HTTP 响应封装）。
package pkg

import (
	"errors" // 引入标准错误包，用于返回自定义 Token 校验错误
	"time"   // 引入时间包，用于计算 JWT 签发时间（iat）和过期时间（exp）

	"github.com/golang-jwt/jwt/v5" // 引入 Go 社区标准 JWT v5 库
)

// Claims 定义写入 JWT Payload（载荷）中的自定义声明结构体。
type Claims struct {
	UserID               uint   `json:"user_id"`  // 当前登录用户主键 ID，供鉴权中间件注入到请求上下文
	Username             string `json:"username"` // 当前登录用户名
	jwt.RegisteredClaims        // 嵌入 JWT 标准声明（包含 ExpiresAt 过期时间、IssuedAt 签发时间等）
}

// GenerateToken 使用 HS256 对称算法为用户签发携带过期时间的 JWT 字符串。
func GenerateToken(userID uint, username, secret string, expireHours int) (string, error) {
	now := time.Now() // 记录当前系统时间，确保 IssuedAt 与 ExpiresAt 基于同一时间点计算
	claims := Claims{
		UserID:   userID,   // 写入用户 ID
		Username: username, // 写入用户名
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(expireHours) * time.Hour)), // 设置过期时间点（exp）
			IssuedAt:  jwt.NewNumericDate(now),                                             // 设置签发时间点（iat）
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims) // 使用 HMAC-SHA256 签名算法构造 Token 对象
	return token.SignedString([]byte(secret))                  // 使用服务端密钥生成最终的“Header.Payload.Signature”三段式字符串
}

// ParseToken 校验 JWT 签名合法性与过期时间，通过后返回解析出的 Claims 数据。
func ParseToken(tokenStr, secret string) (*Claims, error) {
	// 解析并验证 Token 签名以及标准时间字段（如 ExpiresAt 是否已过期）
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (any, error) {
		return []byte(secret), nil // 向验证器提供用于核验签名的服务端密钥字节切片
	})
	if err != nil {
		return nil, err // 签名被篡改、格式错误或已过期时会返回对应错误
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid { // 类型断言还原自定义 Claims 并确认令牌整体有效
		return claims, nil // 校验通过，返回用户信息载荷
	}
	return nil, errors.New("无效的 token") // 兜底拦截异常令牌
}
