// Package controller 负责处理 HTTP 请求：参数解析与校验、提取登录态、调用 Usecase、封装统一 JSON 响应。
package controller

import (
	"strconv" // 引入字符串转换包，解析路径参数 :id

	"gerenxiangmu/internal/constant" // 引入统一业务状态码与 Context Key 常量
	"gerenxiangmu/internal/dto"      // 引入菜品请求/响应 DTO
	"gerenxiangmu/internal/pkg"      // 引入统一响应封装工具
	"gerenxiangmu/internal/usecase"  // 引入菜品业务逻辑层

	"github.com/gin-gonic/gin" // 引入 Gin Web 框架
)

// DishController 负责分发所有 /api/v1/dishes 相关 HTTP 请求（覆盖 V1 列表增删、V3 缓存点赞排行、V4 编辑、V6 安全隔离、V7 食材反查）。
type DishController struct {
	dishUsecase *usecase.DishUsecase // 依赖菜品业务逻辑层
}

// NewDishController 构造并返回一个 DishController 实例。
func NewDishController(dishUsecase *usecase.DishUsecase) *DishController {
	return &DishController{dishUsecase: dishUsecase}
}

// List 处理菜品列表与搜索请求：GET /api/v1/dishes（支持游客与登录用户）。
func (ctrl *DishController) List(c *gin.Context) {
	userID := c.GetUint(constant.CtxUserIDKey) // 游客为 0，已登录为真实用户 ID
	category := c.Query("category")            // 按分类过滤
	keyword := c.Query("keyword")              // 按菜名搜索

	dishes, err := ctrl.dishUsecase.ListDishes(c.Request.Context(), userID, category, keyword)
	if err != nil {
		pkg.Fail(c, constant.CodeServerError, "获取菜品列表失败")
		return
	}
	pkg.Success(c, dishes)
}

// Create 处理新增私房菜请求：POST /api/v1/dishes（V7 支持一并保存 AI 识别的配料、标签、热量和描述）。
func (ctrl *DishController) Create(c *gin.Context) {
	var req dto.CreateDishReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Fail(c, constant.CodeBadRequest, "请填写正确的菜品名称和价格")
		return
	}

	userID := c.GetUint(constant.CtxUserIDKey)
	dish, err := ctrl.dishUsecase.CreateDish(c.Request.Context(), userID, req)
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, err.Error())
		return
	}
	pkg.Success(c, dish)
}

// Update 处理编辑私房菜请求：PUT /api/v1/dishes/:id（V4/V7）。
func (ctrl *DishController) Update(c *gin.Context) {
	idNum, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, "无效的菜品 ID")
		return
	}

	var req dto.UpdateDishReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.Fail(c, constant.CodeBadRequest, "请填写正确的菜品名称和价格")
		return
	}

	userID := c.GetUint(constant.CtxUserIDKey)
	dish, err := ctrl.dishUsecase.UpdateDish(c.Request.Context(), userID, uint(idNum), req)
	if err != nil {
		pkg.Fail(c, constant.CodeForbidden, err.Error())
		return
	}
	pkg.Success(c, dish)
}

// Delete 处理删除私房菜请求：DELETE /api/v1/dishes/:id。
func (ctrl *DishController) Delete(c *gin.Context) {
	idNum, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, "无效的菜品 ID")
		return
	}

	userID := c.GetUint(constant.CtxUserIDKey)
	if err := ctrl.dishUsecase.DeleteDish(c.Request.Context(), userID, uint(idNum)); err != nil {
		pkg.Fail(c, constant.CodeForbidden, err.Error())
		return
	}
	pkg.Success(c, gin.H{"deleted": true})
}

// ToggleLike 处理点赞/取消点赞请求：POST /api/v1/dishes/:id/like（V6 已加入归属校验与 Lua 原子脚本）。
func (ctrl *DishController) ToggleLike(c *gin.Context) {
	idNum, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, "无效的菜品 ID")
		return
	}

	userID := c.GetUint(constant.CtxUserIDKey)
	resp, err := ctrl.dishUsecase.ToggleLike(c.Request.Context(), userID, uint(idNum))
	if err != nil {
		pkg.Fail(c, constant.CodeForbidden, err.Error())
		return
	}
	pkg.Success(c, resp)
}

// HotRanking 处理热门菜品排行榜请求：GET /api/v1/dishes/ranking（V6 结合可选鉴权避免泄露他人私房菜）。
func (ctrl *DishController) HotRanking(c *gin.Context) {
	userID := c.GetUint(constant.CtxUserIDKey) // 游客为 0，仅展示公开招牌菜；已登录可额外包含本人高赞私房菜
	list, err := ctrl.dishUsecase.GetHotRanking(c.Request.Context(), userID, 10)
	if err != nil {
		pkg.Fail(c, constant.CodeServerError, err.Error())
		return
	}
	pkg.Success(c, list)
}

// MatchByIngredients 处理 V7 “冰箱食材反查菜谱”请求：GET /api/v1/dishes/match?ingredients=牛肉,鸡蛋。
func (ctrl *DishController) MatchByIngredients(c *gin.Context) {
	userID := c.GetUint(constant.CtxUserIDKey) // 游客查公开菜单，已登录额外覆盖本人私房菜配料库
	ingredients := c.Query("ingredients")      // 读取逗号/空格分隔的食材关键词
	list, err := ctrl.dishUsecase.MatchDishesByIngredients(c.Request.Context(), userID, ingredients)
	if err != nil {
		pkg.Fail(c, constant.CodeServerError, "匹配菜谱失败")
		return
	}
	pkg.Success(c, list) // 返回按匹配度排序的推荐菜品数组
}
