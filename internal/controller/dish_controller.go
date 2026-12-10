package controller

import (
	"strconv"

	"gerenxiangmu/internal/constant"
	"gerenxiangmu/internal/dto"
	"gerenxiangmu/internal/pkg"
	"gerenxiangmu/internal/usecase"

	"github.com/gin-gonic/gin"
)

type DishController struct {
	dishUsecase *usecase.DishUsecase
}

func NewDishController(dishUsecase *usecase.DishUsecase) *DishController {
	return &DishController{dishUsecase: dishUsecase}
}

// List GET /api/v1/dishes
func (ctrl *DishController) List(c *gin.Context) {
	userID := c.GetUint(constant.CtxUserIDKey) // 未登录时默认为 0
	category := c.Query("category")
	keyword := c.Query("keyword")

	dishes, err := ctrl.dishUsecase.ListDishes(userID, category, keyword)
	if err != nil {
		pkg.Fail(c, constant.CodeServerError, "获取菜品列表失败")
		return
	}
	pkg.Success(c, dishes)
}

// Create POST /api/v1/dishes
func (ctrl *DishController) Create(c *gin.Context) {
	var req dto.CreateDishReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Fail(c, constant.CodeBadRequest, "请填写正确的菜品名称和价格")
		return
	}

	userID := c.GetUint(constant.CtxUserIDKey)
	dish, err := ctrl.dishUsecase.CreateDish(userID, req)
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, err.Error())
		return
	}
	pkg.Success(c, dish)
}

// Delete DELETE /api/v1/dishes/:id
func (ctrl *DishController) Delete(c *gin.Context) {
	idNum, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, "无效的菜品 ID")
		return
	}

	userID := c.GetUint(constant.CtxUserIDKey)
	if err := ctrl.dishUsecase.DeleteDish(userID, uint(idNum)); err != nil {
		pkg.Fail(c, constant.CodeForbidden, err.Error())
		return
	}
	pkg.Success(c, gin.H{"deleted": true})
}