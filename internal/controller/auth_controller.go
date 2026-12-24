// Package controller 负责处理 HTTP 请求：参数解析与校验、提取登录态、调用 Usecase、封装统一 JSON 响应。
package controller

import (
	"gerenxiangmu/internal/constant" // 引入统一业务状态码与 Gin Context Key 常量
	"gerenxiangmu/internal/dto"      // 引入注册、登录入参 DTO
	"gerenxiangmu/internal/pkg"      // 引入统一响应封装函数
	"gerenxiangmu/internal/usecase"  // 引入认证业务逻辑层

	"github.com/gin-gonic/gin" // 引入 Gin Web 框架
)

// AuthController 负责分发 /api/v1/auth 下的注册、登录、获取当前用户与 V4 退出登录请求。
type AuthController struct {
	authUsecase *usecase.AuthUsecase // 依赖认证业务用例层
}

// NewAuthController 构造并返回一个 AuthController 实例。
func NewAuthController(authUsecase *usecase.AuthUsecase) *AuthController {
	return &AuthController{authUsecase: authUsecase} // 注入认证业务层
}

// Register 处理注册请求：POST /api/v1/auth/register（公开接口）。
func (ctrl *AuthController) Register(c *gin.Context) {
	var req dto.RegisterReq // 声明注册请求结构体
	if err := c.ShouldBindJSON(&req); err != nil { // 绑定 JSON 并校验用户名长度(3~20)与密码长度(6~50)
		pkg.Fail(c, constant.CodeBadRequest, "参数格式不正确（用户名至少3位，密码至少6位）")
		return
	}

	user, err := ctrl.authUsecase.Register(req) // 调用业务层校验邀请码、查重、加密并入库
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, err.Error())
		return
	}
	pkg.Success(c, user) // 返回新建用户的基础资料
}

// Login 处理登录请求：POST /api/v1/auth/login（公开接口，V4 登录后会同步写入 Redis 在线态）。
func (ctrl *AuthController) Login(c *gin.Context) {
	var req dto.LoginReq // 声明登录请求结构体
	if err := c.ShouldBindJSON(&req); err != nil { // 校验用户名与密码非空
		pkg.Fail(c, constant.CodeBadRequest, "请输入用户名和密码")
		return
	}

	resp, err := ctrl.authUsecase.Login(c.Request.Context(), req) // 核验密码、签发 JWT 并写入 Redis 在线态
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, err.Error())
		return
	}
	pkg.Success(c, resp) // 返回 Token 与用户信息
}

// Logout 处理退出登录请求：POST /api/v1/auth/logout（V4 新增，需登录鉴权）。
func (ctrl *AuthController) Logout(c *gin.Context) {
	userID := c.GetUint(constant.CtxUserIDKey) // 从鉴权中间件注入的 Context 中取出当前用户 ID
	if err := ctrl.authUsecase.Logout(c.Request.Context(), userID); err != nil { // 删除 Redis 中的登录在线态 Key
		pkg.Fail(c, constant.CodeServerError, "退出登录失败")
		return
	}
	pkg.Success(c, gin.H{"logout": true}) // 返回退出成功确认
}

// Me 处理获取当前登录用户信息请求：GET /api/v1/auth/me（需登录鉴权）。
func (ctrl *AuthController) Me(c *gin.Context) {
	userID := c.GetUint(constant.CtxUserIDKey) // 取出当前已通过 JWT+Redis 双校验的用户 ID
	user, err := ctrl.authUsecase.GetProfile(userID) // 查库返回最新昵称与账号信息
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, err.Error())
		return
	}
	pkg.Success(c, user) // 返回用户资料
}
