// Package dto 定义 HTTP 接口层的请求入参和响应出参结构体（Data Transfer Object）。
package dto

// CreateOrderItemReq 表示下单请求中单个菜品项的参数结构（V2）。
// 仅接收菜品 ID 和数量，不信任前端传入的单价，单价统一由后端查库计算。
type CreateOrderItemReq struct {
	DishID   uint `json:"dish_id" binding:"required,gt=0"`         // 菜品 ID：必填且必须大于 0
	Quantity int  `json:"quantity" binding:"required,gt=0,lte=99"` // 购买数量：必填，范围限定在 1~99 份，防止恶意超大数量
}

// CreateOrderReq 表示创建订单接口（POST /api/v1/orders）的请求体（V2）。
type CreateOrderReq struct {
	Items  []CreateOrderItemReq `json:"items" binding:"required,min=1,dive"` // 点单菜品列表：必填、至少 1 道菜，dive 表示深入校验切片内每个元素
	Remark string               `json:"remark" binding:"max=200"`            // 下单备注：选填，最多 200 个字符
}

// UpdateOrderStatusReq 表示修改订单状态接口（PATCH /api/v1/orders/:id/status）的请求体（V2）。
type UpdateOrderStatusReq struct {
	Status string `json:"status" binding:"required,oneof=completed cancelled"` // 目标状态：必填，且仅允许流转为 completed（已完成）或 cancelled（已取消）
}
