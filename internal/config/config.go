// Package config 负责加载、解析 YAML 配置文件，并支持通过环境变量安全覆写敏感凭据（V6 12-Factor 规范）。
package config

import (
	"fmt"     // 引入格式化包，用于包装配置文件读取与解析错误
	"os"      // 引入操作系统包，用于读取本地文件与系统环境变量
	"strconv" // 引入字符串转换包，将环境变量中的整数配额/超时转为 int
	"strings" // 引入字符串包，处理逗号分隔的跨域白名单与可信代理列表

	"gopkg.in/yaml.v3" // 引入 YAML v3 解析库
)

// Config 是整个应用的根配置结构体，覆盖 V1-V7 全部模块配置。
type Config struct {
	Server   ServerConfig   `yaml:"server"`   // HTTP 服务端口配置
	MySQL    MySQLConfig    `yaml:"mysql"`    // MySQL 数据库连接配置
	Redis    RedisConfig    `yaml:"redis"`    // Redis 连接配置
	Auth     AuthConfig     `yaml:"auth"`     // JWT 密钥、有效期与邀请码配置
	Upload   UploadConfig   `yaml:"upload"`   // 图片上传落地目录与体积限制配置
	Security SecurityConfig `yaml:"security"` // V6 安全配置：CORS 白名单、可信代理、防爆破阈值
	AI       AIConfig       `yaml:"ai"`       // V7 AI 多模态识菜配置：协议地址、模型名、API Key、日配额
}

// ServerConfig 保存 HTTP 服务监听端口。
type ServerConfig struct {
	Port string `yaml:"port"` // 服务监听端口（本地默认 8081，生产容器默认 8080）
}

// MySQLConfig 保存连接 MySQL 所需的主机、端口、账号、密码和库名。
type MySQLConfig struct {
	Host     string `yaml:"host"`     // 数据库主机地址（本地 127.0.0.1，容器内网 mysql）
	Port     string `yaml:"port"`     // 数据库端口（本地映射 3307，容器内网 3306）
	User     string `yaml:"user"`     // 数据库用户名
	Password string `yaml:"password"` // 数据库密码（生产推荐用环境变量 MYSQL_PASSWORD 覆盖）
	DBName   string `yaml:"dbname"`   // 目标业务库名
}

// RedisConfig 保存连接 Redis 所需的地址、密码和逻辑库编号。
type RedisConfig struct {
	Addr     string `yaml:"addr"`     // Redis 服务地址
	Password string `yaml:"password"` // Redis 密码（生产推荐用环境变量 REDIS_PASSWORD 覆盖）
	DB       int    `yaml:"db"`       // Redis 逻辑库编号（0~15）
}

// AuthConfig 保存认证、Token 有效期与邀请码注册配置。
type AuthConfig struct {
	JWTSecret   string `yaml:"jwt_secret"`   // HS256 签名密钥（生产推荐用环境变量 JWT_SECRET 覆盖）
	ExpireHours int    `yaml:"expire_hours"` // Token 有效小时数（同时控制 V4 Redis 在线态 TTL）
	InviteCode  string `yaml:"invite_code"`  // 注册邀请码（留空则关闭邀请码校验）
}

// UploadConfig 保存图片上传目录与单文件最大体积限制。
type UploadConfig struct {
	Dir       string `yaml:"dir"`         // 上传图片保存目录（默认 ./uploads）
	MaxSizeMB int64  `yaml:"max_size_mb"` // V6：允许上传的单张图片最大体积（单位 MB，默认 5MB）
}

// SecurityConfig 保存 V6 安全加固相关参数。
type SecurityConfig struct {
	AllowedOrigins    []string `yaml:"allowed_origins"`     // CORS 允许的源白名单（为空时仅放行同源与本地 localhost）
	TrustedProxies    []string `yaml:"trusted_proxies"`     // 可信反向代理 IP/网段列表，防止伪造 X-Forwarded-For 绕过限流
	LoginMaxFailures  int      `yaml:"login_max_failures"`  // 连续登录失败触发锁定的最大次数（默认 5 次）
	LoginLockMinutes  int      `yaml:"login_lock_minutes"`  // 触发防爆破锁定的时长（单位分钟，默认 15 分钟）
	AuthRatePerMinute int64    `yaml:"auth_rate_per_min"`   // 登录/注册接口单 IP 每分钟最大请求数（默认 20 次）
}

// AIConfig 保存 V7 AI 多模态视觉识菜引擎配置（默认兼容 OpenAI Vision 协议，未填 Key 自动走本地 Mock 演示）。
type AIConfig struct {
	Provider       string `yaml:"provider"`        // 提供商模式："openai_compatible"（真实视觉大模型）或 "mock"（本地智能演示兜底）
	BaseURL        string `yaml:"base_url"`        // OpenAI 兼容接口根地址（如通义千问/豆包/OpenAI 的 /v1 端点）
	APIKey         string `yaml:"api_key"`         // 模型访问密钥（强烈建议通过环境变量 AI_API_KEY 注入，不提交到 Git）
	Model          string `yaml:"model"`           // 视觉模型名称（如 qwen-vl-plus / gpt-4o-mini / doubao-vision）
	TimeoutSeconds int    `yaml:"timeout_seconds"` // 调用外部大模型的最长超时秒数（默认 25 秒）
	DailyQuota     int64  `yaml:"daily_quota"`     // 每个登录用户每天允许调用 AI 识图的最大次数（防刷爆账单，默认 20 次）
}

// LoadConfig 从指定路径读取 YAML 配置，补齐安全默认值，并应用环境变量覆写（环境变量优先级高于 YAML）。
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path) // 一次性读取配置文件字节内容
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg Config // 声明配置结构体实例
	if err := yaml.Unmarshal(data, &cfg); err != nil { // 反序列化 YAML 内容
		return nil, fmt.Errorf("解析 YAML 配置失败: %w", err)
	}

	applyEnvOverrides(&cfg) // V6：用环境变量覆盖敏感密码与 AI 密钥，避免生产凭据硬编码在文件里
	applyDefaults(&cfg)     // 为未显式填写的配置项填充安全的默认值

	return &cfg, nil
}

// applyEnvOverrides 允许运维在容器或宿主机中通过环境变量动态注入密钥，优先级高于配置文件。
func applyEnvOverrides(cfg *Config) {
	if v := strings.TrimSpace(os.Getenv("MYSQL_PASSWORD")); v != "" {
		cfg.MySQL.Password = v // 覆写 MySQL 密码
	}
	if v := strings.TrimSpace(os.Getenv("REDIS_PASSWORD")); v != "" {
		cfg.Redis.Password = v // 覆写 Redis 密码
	}
	if v := strings.TrimSpace(os.Getenv("JWT_SECRET")); v != "" {
		cfg.Auth.JWTSecret = v // 覆写 JWT 签名密钥
	}
	if v := strings.TrimSpace(os.Getenv("INVITE_CODE")); v != "" {
		cfg.Auth.InviteCode = v // 覆写注册邀请码
	}
	if v := strings.TrimSpace(os.Getenv("ALLOWED_ORIGINS")); v != "" {
		cfg.Security.AllowedOrigins = splitCSV(v) // 解析逗号分隔的 CORS 白名单
	}
	if v := strings.TrimSpace(os.Getenv("AI_PROVIDER")); v != "" {
		cfg.AI.Provider = v // 覆写 AI 提供商模式
	}
	if v := strings.TrimSpace(os.Getenv("AI_BASE_URL")); v != "" {
		cfg.AI.BaseURL = v // 覆写 OpenAI 兼容接口 BaseURL
	}
	if v := strings.TrimSpace(os.Getenv("AI_API_KEY")); v != "" {
		cfg.AI.APIKey = v // 覆写 AI API Key
	}
	if v := strings.TrimSpace(os.Getenv("AI_MODEL")); v != "" {
		cfg.AI.Model = v // 覆写视觉模型名称
	}
	if v := strings.TrimSpace(os.Getenv("AI_DAILY_QUOTA")); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			cfg.AI.DailyQuota = n // 覆写用户每日 AI 识图配额
		}
	}
}

// applyDefaults 为所有可选或新增的 V6/V7 配置项填充稳健的默认值，保证老配置文件也能零报错平滑升级。
func applyDefaults(cfg *Config) {
	if cfg.Server.Port == "" {
		cfg.Server.Port = "8080" // 默认监听 8080 端口
	}
	if cfg.Auth.ExpireHours <= 0 {
		cfg.Auth.ExpireHours = 168 // 默认 Token 有效期 7 天
	}
	if cfg.Upload.Dir == "" {
		cfg.Upload.Dir = "./uploads" // 默认上传目录
	}
	if cfg.Upload.MaxSizeMB <= 0 {
		cfg.Upload.MaxSizeMB = 5 // V6：默认单张图片不超过 5MB
	}
	if cfg.Security.LoginMaxFailures <= 0 {
		cfg.Security.LoginMaxFailures = 5 // V6：连续输错 5 次密码触发锁定
	}
	if cfg.Security.LoginLockMinutes <= 0 {
		cfg.Security.LoginLockMinutes = 15 // V6：默认锁定 15 分钟
	}
	if cfg.Security.AuthRatePerMinute <= 0 {
		cfg.Security.AuthRatePerMinute = 20 // V6：登录/注册接口每分钟限流 20 次/IP
	}
	if cfg.AI.Provider == "" {
		cfg.AI.Provider = "openai_compatible" // V7：默认按 OpenAI 兼容协议初始化（无 APIKey 时自动降级 Mock 演示）
	}
	if cfg.AI.BaseURL == "" {
		cfg.AI.BaseURL = "https://dashscope.aliyuncs.com/compatible-mode/v1" // 默认指向通义千问 OpenAI 兼容端点，可随时替换
	}
	if cfg.AI.Model == "" {
		cfg.AI.Model = "qwen-vl-plus" // 默认多模态视觉模型名称
	}
	if cfg.AI.TimeoutSeconds <= 0 {
		cfg.AI.TimeoutSeconds = 25 // 视觉大模型推理耗时较长，默认给足 25 秒独立超时
	}
	if cfg.AI.DailyQuota <= 0 {
		cfg.AI.DailyQuota = 20 // V7：默认每名用户每天最多 20 次 AI 识图，防止刷爆 API 费用
	}
}

// splitCSV 将逗号分隔的环境变量字符串拆分为去空格后的非空切片。
func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",") // 按英文逗号切分
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p) // 清理首尾空白
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
