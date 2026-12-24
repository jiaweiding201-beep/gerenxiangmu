// Package controller 负责处理 HTTP 请求：参数解析与校验、提取登录态、调用 Usecase、封装统一 JSON 响应。
package controller

import (
	"strconv" // 引入字符串转换包，用于将 URL 路径参数 id 转为无符号整数

	"gerenxiangmu/internal/constant" // 引入统一业务状态码与 Context Key 常量
	"gerenxiangmu/internal/dto"      // 引入订单接口入参 DTO
	"gerenxiangmu/internal/pkg"      // 引入统一响应封装工具（Success / Fail）
	"gerenxiangmu/internal/usecase"  // 引入订单业务逻辑层

	"github.com/gin-gonic/gin" // 引入 Gin Web 框架
)

// OrderController 负责接收并分发所有 /api/v1/orders 订单相关 HTTP 请求（V2）。
type OrderController struct {
	orderUsecase *usecase.OrderUsecase // 依赖订单业务逻辑层
}

// NewOrderController 构造并返回一个 OrderController 实例。
func NewOrderController(orderUsecase *usecase.OrderUsecase) *OrderController {
	return &OrderController{orderUsecase: orderUsecase} // 注入订单业务用例
}

// Create 处理下单请求：POST /api/v1/orders（需登录鉴权）。
func (ctrl *OrderController) Create(c *gin.Context) {
	var req dto.CreateOrderReq // 声明下单请求参数结构体
	if err := c.ShouldBindJSON(&req); err != nil { // 解析 JSON 请求体并自动触发 DTO 上的 binding 校验规则
		pkg.Fail(c, constant.CodeBadRequest, "请先选择至少一道菜品再下单") // 参数不合法直接返回 400
		return
	}

	userID := c.GetUint(constant.CtxUserIDKey)             // 从 Gin Context 中取出 JWT 中间件注入的当前登录用户 ID
	order, err := ctrl.orderUsecase.CreateOrder(userID, req) // 调用业务层校验菜品、计算总价并事务落库
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, err.Error()) // 业务校验失败（如菜品不存在/无权下单）返回具体原因
		return
	}
	pkg.Success(c, order) // 返回 code=0 及刚生成的完整订单详情
}

// List 处理查询历史订单请求：GET /api/v1/orders（需登录鉴权）。
func (ctrl *OrderController) List(c *gin.Context) {
	userID := c.GetUint(constant.CtxUserIDKey)           // 获取当前登录用户 ID，仅查询自己的订单
	orders, err := ctrl.orderUsecase.ListMyOrders(userID) // 查询订单列表及关联明细
	if err != nil {
		pkg.Fail(c, constant.CodeServerError, "获取订单列表失败") // 数据库异常返回 500
		return
	}
	pkg.Success(c, orders) // 返回订单数组
}

// UpdateStatus 处理订单状态流转请求：PATCH /api/v1/orders/:id/status（需登录鉴权）。
func (ctrl *OrderController) UpdateStatus(c *gin.Context) {
	idNum, err := strconv.ParseUint(c.Param("id"), 10, 64) // 解析路径参数 :id 为 10 进制 64 位无符号整数
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, "无效的订单 ID") // ID 非数字或为负数时拦截
		return
	}

	var req dto.UpdateOrderStatusReq // 声明状态更新请求体
	if err := c.ShouldBindJSON(&req); err != nil { // 校验目标状态是否属于 completed 或 cancelled
		pkg.Fail(c, constant.CodeBadRequest, "无效的目标状态（仅支持 completed 或 cancelled）")
		return
	}

	userID := c.GetUint(constant.CtxUserIDKey)                                     // 提取当前操作人 ID
	order, err := ctrl.orderUsecase.UpdateOrderStatus(userID, uint(idNum), req.Status) // 校验归属与状态机并更新数据库
	if err != nil {
		pkg.Fail(c, constant.CodeBadRequest, err.Error()) // 无权操作或订单已结束时返回错误提示
		return
	}
	pkg.Success(c, order) // 返回状态更新后的最新订单对象
}
