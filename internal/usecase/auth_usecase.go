package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gerenxiangmu/internal/config"
	"gerenxiangmu/internal/dto"
	"gerenxiangmu/internal/entity"
	"gerenxiangmu/internal/pkg"
	"gerenxiangmu/internal/repository"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type AuthUsecase struct {
	userRepo *repository.UserRepository
	rdb      *redis.Client
	authCfg  config.AuthConfig
}

func NewAuthUsecase(userRepo *repository.UserRepository, rdb *redis.Client, authCfg config.AuthConfig) *AuthUsecase {
	return &AuthUsecase{
		userRepo: userRepo,
		rdb:      rdb,
		authCfg:  authCfg,
	}
}

// Register 用户注册（包含邀请码鉴权 + 密码加密）
func (u *AuthUsecase) Register(req dto.RegisterReq) (*dto.UserInfoResp, error) {
	// 1. 校验注册邀请码（如果在 config.yaml 里配置了 invite_code）
	if u.authCfg.InviteCode != "" && req.InviteCode != u.authCfg.InviteCode {
		return nil, errors.New("注册邀请码不正确")
	}

	// 2. 检查用户名是否已被注册
	_, err := u.userRepo.FindByUsername(req.Username)
	if err == nil {
		return nil, errors.New("该用户名已被注册")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// 3. 对密码进行 bcrypt 加密（数据库里绝对不能存明文密码）
	hashedPwd, err := pkg.HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("密码加密失败")
	}

	nickname := req.Nickname
	if nickname == "" {
		nickname = req.Username
	}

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

// Login 用户登录（校验密码 + 生成 JWT + 记录到 Redis）
func (u *AuthUsecase) Login(ctx context.Context, req dto.LoginReq) (*dto.LoginResp, error) {
	user, err := u.userRepo.FindByUsername(req.Username)
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	if !pkg.CheckPassword(user.PasswordHash, req.Password) {
		return nil, errors.New("用户名或密码错误")
	}

	token, err := pkg.GenerateToken(user.ID, user.Username, u.authCfg.JWTSecret, u.authCfg.ExpireHours)
	if err != nil {
		return nil, errors.New("生成登录凭证失败")
	}

	// 顺手把当前登录态存一份到 Redis（方便 V2 做单点登录或强制下线）
	redisKey := fmt.Sprintf("kitchen:login:%d", user.ID)
	expire := time.Duration(u.authCfg.ExpireHours) * time.Hour
	_ = u.rdb.Set(ctx, redisKey, token, expire).Err()

	return &dto.LoginResp{
		Token: token,
		User: dto.UserInfoResp{
			ID:       user.ID,
			Username: user.Username,
			Nickname: user.Nickname,
		},
	}, nil
}

// GetProfile 获取当前登录用户信息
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