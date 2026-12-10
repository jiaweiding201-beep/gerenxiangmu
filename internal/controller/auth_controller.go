package controller

import (
	"gerenxiangmu/internal/constant"
	"gerenxiangmu/internal/dto"
	"gerenxiangmu/internal/pkg"
	"gerenxiangmu/internal/usecase"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	authUsecase *usecase.AuthUsecase
}

func NewAuthController(authUsecase *usecase.AuthUsecase) *AuthController {
	return &AuthController{authUsecase: authUsecase}
}

// Register POST /api/v1/auth/register
func (ctrl *AuthController) Register(c *gin.Context) {
	var req dto.RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Fail(c, constant.CodeBadRequest, "参数格式不正确（用户名至少3位，密码至少6位）")
		return
	}

	user, err := ctrl.authUsecase.Register(req)
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, err.Error())
		return
	}
	pkg.Success(c, user)
}

// Login POST /api/v1/auth/login
func (ctrl *AuthController) Login(c *gin.Context) {
	var req dto.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Fail(c, constant.CodeBadRequest, "请输入用户名和密码")
		return
	}

	resp, err := ctrl.authUsecase.Login(c.Request.Context(), req)
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, err.Error())
		return
	}
	pkg.Success(c, resp)
}

// Me GET /api/v1/auth/me
func (ctrl *AuthController) Me(c *gin.Context) {
	userID := c.GetUint(constant.CtxUserIDKey)
	user, err := ctrl.authUsecase.GetProfile(userID)
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, err.Error())
		return
	}
	pkg.Success(c, user)
}