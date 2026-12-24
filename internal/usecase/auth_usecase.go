// Package usecase 负责编排核心业务规则，位于 Controller（接口层）和 Repository（数据层）之间。
package usecase

import (
	"context" // 引入上下文包，透传超时与取消信号到 Redis 操作
	"errors"  // 引入标准错误包，构造业务可读错误提示
	"fmt"     // 引入格式化包，拼接 Redis 在线态 Key 与登录防爆破 Key
	"strings" // 引入字符串包，统一小写化用户名作为防爆破锁定键
	"time"    // 引入时间包，计算 Token 过期时长与防爆破锁定剩余时长

	"gerenxiangmu/internal/config"     // 引入认证与 V6 安全配置
	"gerenxiangmu/internal/dto"        // 引入注册/登录请求与响应结构体
	"gerenxiangmu/internal/entity"     // 引入用户实体定义
	"gerenxiangmu/internal/pkg"        // 引入 bcrypt 加密与 JWT 签发工具
	"gerenxiangmu/internal/repository" // 引入用户表仓储

	"github.com/redis/go-redis/v9" // 引入 Redis 客户端，实现 V4 在线态与 V6 登录防爆破锁定
	"gorm.io/gorm"                 // 引入 GORM 错误常量，区分记录不存在与数据库异常
)

// Redis Key 命名模板：
const (
	authLoginKeyFmt    = "kitchen:login:%d"        // V4 用户唯一在线态 Key（存储当前有效 JWT）
	authFailCountFmt   = "kitchen:auth:fail:%s"    // V6 登录防爆破失败计数 Key（按用户名统计窗口内输错次数）
	authLockKeyFmt     = "kitchen:auth:lock:%s"    // V6 账号临时锁定 Key（连续输错超阈值后写入并设置锁定 TTL）
)

// AuthUsecase 封装用户注册、登录（含 V6 防爆破锁定）、资料查询及 V4 主动退出下线等认证业务逻辑。
type AuthUsecase struct {
	userRepo *repository.UserRepository // MySQL 用户表仓储
	rdb      *redis.Client              // Redis 客户端，用于 V4 在线态与 V6 登录防爆破
	authCfg  config.AuthConfig          // 认证配置（JWT 密钥、有效期、邀请码）
	secCfg   config.SecurityConfig      // V6 安全配置（最大失败次数、锁定时长）
}

// NewAuthUsecase 构造并返回一个 AuthUsecase 实例。
func NewAuthUsecase(userRepo *repository.UserRepository, rdb *redis.Client, authCfg config.AuthConfig, secCfg config.SecurityConfig) *AuthUsecase {
	return &AuthUsecase{
		userRepo: userRepo, // 注入用户仓储
		rdb:      rdb,      // 注入 Redis 客户端
		authCfg:  authCfg,  // 注入认证配置
		secCfg:   secCfg,   // 注入 V6 安全配置
	}
}

// Register 处理邀请码注册：校验邀请码 -> 用户名查重 -> bcrypt 加盐哈希密码 -> 写入 MySQL。
func (u *AuthUsecase) Register(req dto.RegisterReq) (*dto.UserInfoResp, error) {
	// 第一步：若配置了注册邀请码，则强制核对
	if u.authCfg.InviteCode != "" && req.InviteCode != u.authCfg.InviteCode {
		return nil, errors.New("注册邀请码不正确")
	}

	// 第二步：检查用户名是否已被注册
	_, err := u.userRepo.FindByUsername(req.Username)
	if err == nil {
		return nil, errors.New("该用户名已被注册")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err // 数据库故障直接上抛
	}

	// 第三步：bcrypt 不可逆加盐哈希密码
	hashedPwd, err := pkg.HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("密码加密失败")
	}

	// 第四步：未填昵称时默认使用用户名
	nickname := strings.TrimSpace(req.Nickname)
	if nickname == "" {
		nickname = req.Username
	}

	// 第五步：组装用户实体并落库
	user := &entity.User{
		Username:     req.Username,
		PasswordHash: hashedPwd,
		Nickname:     nickname,
	}
	if err := u.userRepo.Create(user); err != nil {
		return nil, errors.New("创建用户失败")
	}

	return &dto.UserInfoResp{
		ID:       user.ID,
		Username: user.Username,
		Nickname: user.Nickname,
	}, nil
}

// Login 处理用户登录：V6 账号锁定检查 -> 校验密码 -> 失败累计数/锁定 -> 签发 JWT -> 写入 V4 Redis 在线态。
func (u *AuthUsecase) Login(ctx context.Context, req dto.LoginReq) (*dto.LoginResp, error) {
	normUser := strings.ToLower(strings.TrimSpace(req.Username)) // 统一小写化用户名，防止通过大小写切换绕过失败计数

	// 第一步（V6 防爆破）：检查该账号是否正处于失败次数过多触发的临时锁定期
	if err := u.checkAccountLocked(ctx, normUser); err != nil {
		return nil, err
	}

	// 第二步：查询用户并验证 bcrypt 密码（用户名不存在与密码错误返回统一文案，防止枚举探测有效账号）
	user, err := u.userRepo.FindByUsername(req.Username)
	if err != nil || !pkg.CheckPassword(user.PasswordHash, req.Password) {
		return nil, u.recordLoginFailure(ctx, normUser) // 记录一次失败并在达到阈值时锁定账号
	}

	// 第三步：密码核验通过，立即清理历史失败计数
	u.clearLoginFailures(ctx, normUser)

	// 第四步：签发携带 userID 与过期时间的 HS256 JWT
	token, err := pkg.GenerateToken(user.ID, user.Username, u.authCfg.JWTSecret, u.authCfg.ExpireHours)
	if err != nil {
		return nil, errors.New("生成登录凭证失败")
	}

	// 第五步（V4 单点互踢核心）：将最新 Token 写入 Redis，直接覆盖旧设备的在线态凭证
	if u.rdb != nil {
		redisKey := fmt.Sprintf(authLoginKeyFmt, user.ID)
		expire := time.Duration(u.authCfg.ExpireHours) * time.Hour
		_ = u.rdb.Set(ctx, redisKey, token, expire).Err()
	}

	return &dto.LoginResp{
		Token: token,
		User: dto.UserInfoResp{
			ID:       user.ID,
			Username: user.Username,
			Nickname: user.Nickname,
		},
	}, nil
}

// checkAccountLocked 检查指定账号是否因连续输错密码而被 Redis 临时锁定（V6）。
func (u *AuthUsecase) checkAccountLocked(ctx context.Context, normUser string) error {
	if u.rdb == nil || normUser == "" {
		return nil
	}
	lockKey := fmt.Sprintf(authLockKeyFmt, normUser)
	ttl, err := u.rdb.TTL(ctx, lockKey).Result() // 读取锁定键剩余有效期
	if err == nil && ttl > 0 {
		mins := int(ttl.Minutes()) + 1 // 向上取整展示剩余锁定分钟数
		return fmt.Errorf("密码连续错误次数过多，账号已临时锁定，请约 %d 分钟后再试", mins)
	}
	return nil
}

// recordLoginFailure 累加指定账号的登录失败次数，一旦达到配置阈值即写入临时锁定键（V6）。
func (u *AuthUsecase) recordLoginFailure(ctx context.Context, normUser string) error {
	if u.rdb == nil || normUser == "" {
		return errors.New("用户名或密码错误")
	}
	maxFailures := u.secCfg.LoginMaxFailures
	if maxFailures <= 0 {
		maxFailures = 5
	}
	lockDuration := time.Duration(u.secCfg.LoginLockMinutes) * time.Minute
	if lockDuration <= 0 {
		lockDuration = 15 * time.Minute
	}

	failKey := fmt.Sprintf(authFailCountFmt, normUser)
	count, err := u.rdb.Incr(ctx, failKey).Result() // 失败计数 +1
	if err == nil {
		if count == 1 {
			_ = u.rdb.Expire(ctx, failKey, lockDuration).Err() // 首次失败时设置统计窗口时长
		}
		if int(count) >= maxFailures { // 达到最大容错次数，立即写入锁定键并清零计数器
			_ = u.rdb.Set(ctx, fmt.Sprintf(authLockKeyFmt, normUser), "1", lockDuration).Err()
			_ = u.rdb.Del(ctx, failKey).Err()
			return fmt.Errorf("密码连续输错 %d 次，账号已临时锁定 %d 分钟", maxFailures, int(lockDuration.Minutes()))
		}
		remain := maxFailures - int(count) // 计算剩余尝试机会，提升友好提示
		return fmt.Errorf("用户名或密码错误（还可尝试 %d 次）", remain)
	}
	return errors.New("用户名或密码错误")
}

// clearLoginFailures 在登录成功后清除该账号的失败尝试计数（V6）。
func (u *AuthUsecase) clearLoginFailures(ctx context.Context, normUser string) {
	if u.rdb == nil || normUser == "" {
		return
	}
	_ = u.rdb.Del(ctx, fmt.Sprintf(authFailCountFmt, normUser)).Err()
}

// Logout 处理主动退出登录（V4 核心）：删除 Redis 在线态 Key，使旧 Token 立即作废。
func (u *AuthUsecase) Logout(ctx context.Context, userID uint) error {
	if u.rdb == nil {
		return nil
	}
	redisKey := fmt.Sprintf(authLoginKeyFmt, userID)
	return u.rdb.Del(ctx, redisKey).Err()
}

// GetProfile 根据当前登录用户 ID 查询脱敏后的个人基础资料。
func (u *AuthUsecase) GetProfile(userID uint) (*dto.UserInfoResp, error) {
	user, err := u.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("用户不存在")
	}
	return &dto.UserInfoResp{
		ID:       user.ID,
		Username: user.Username,
		Nickname: user.Nickname,
	}, nil
}
