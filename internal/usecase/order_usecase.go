// Package usecase 负责编排核心业务规则，位于 Controller（接口层）和 Repository（数据层）之间。
package usecase

import (
	"errors"  // 引入标准错误包，构造业务提示错误
	"fmt"     // 引入格式化包，拼接唯一订单号与动态错误消息
	"math"    // 引入数学包，对浮点金额进行两位小数四舍五入
	"strings" // 引入字符串包，清理下单备注空白字符
	"time"    // 引入时间包，用于生成可读业务订单号

	"gerenxiangmu/internal/constant"   // 引入订单状态枚举常量
	"gerenxiangmu/internal/dto"        // 引入下单请求入参结构体
	"gerenxiangmu/internal/entity"     // 引入订单与明细数据库实体
	"gerenxiangmu/internal/repository" // 引入订单与菜品仓储
)

// OrderUsecase 封装订单相关的核心业务逻辑：下单校验、价格快照计算、历史查询与 V6 并发安全状态流转。
type OrderUsecase struct {
	orderRepo *repository.OrderRepository // 订单数据仓储
	dishRepo  *repository.DishRepository  // 菜品数据仓储
}

// NewOrderUsecase 构造并返回一个 OrderUsecase 实例。
func NewOrderUsecase(orderRepo *repository.OrderRepository, dishRepo *repository.DishRepository) *OrderUsecase {
	return &OrderUsecase{
		orderRepo: orderRepo,
		dishRepo:  dishRepo,
	}
}

// CreateOrder 执行完整下单流程：菜品权限校验 -> 生成价格快照 -> 后端算总价 -> 生成订单号 -> 事务入库（V2 核心）。
func (u *OrderUsecase) CreateOrder(userID uint, req dto.CreateOrderReq) (*entity.Order, error) {
	orderItems := make([]entity.OrderItem, 0, len(req.Items)) // 预分配明细切片容量
	var totalAmount float64                                   // 订单总金额累加器

	// 逐一校验选购的每道菜品并从 MySQL 读取权威单价固化为快照
	for _, item := range req.Items {
		dish, err := u.dishRepo.FindByID(item.DishID)
		if err != nil {
			return nil, fmt.Errorf("菜品(ID=%d)不存在或已下架", item.DishID)
		}
		if !dish.IsDefault && dish.UserID != userID { // 防越权下单他人私房菜
			return nil, fmt.Errorf("无权点单菜品「%s」", dish.Name)
		}
		orderItems = append(orderItems, entity.OrderItem{
			DishID:   dish.ID,
			DishName: dish.Name,     // 菜名快照
			Price:    dish.Price,    // 单价快照
			Quantity: item.Quantity, // 份数
		})
		totalAmount += dish.Price * float64(item.Quantity)
	}

	totalAmount = math.Round(totalAmount*100) / 100 // 两位小数四舍五入，消除浮点尾数
	now := time.Now()
	orderNo := fmt.Sprintf("ORD%s%04d%03d", now.Format("20060102150405"), userID%10000, now.Nanosecond()/1e6)

	order := &entity.Order{
		OrderNo:     orderNo,
		UserID:      userID,
		TotalAmount: totalAmount,
		Status:      constant.OrderStatusPending,
		Remark:      strings.TrimSpace(req.Remark),
		Items:       orderItems,
	}

	if err := u.orderRepo.CreateWithItems(order); err != nil { // 开启 MySQL 事务原子写主从表
		return nil, errors.New("创建订单失败，请稍后重试")
	}
	return order, nil
}

// ListMyOrders 查询当前登录用户的全部历史订单（含明细）。
func (u *OrderUsecase) ListMyOrders(userID uint) ([]entity.Order, error) {
	return u.orderRepo.ListByUserID(userID)
}

// UpdateOrderStatus 执行订单状态机流转（V6 升级：基于数据库条件更新乐观锁，彻底消除高并发竞态）。
func (u *OrderUsecase) UpdateOrderStatus(userID uint, orderID uint, newStatus string) (*entity.Order, error) {
	order, err := u.orderRepo.FindByID(orderID) // 先查出订单用于给出精确的业务错误原因
	if err != nil {
		return nil, errors.New("订单不存在")
	}
	if order.UserID != userID { // 归属权限守卫
		return nil, errors.New("无权操作他人的订单")
	}
	if order.Status != constant.OrderStatusPending { // 前置快速失败守卫
		return nil, errors.New("该订单已结束，不能再修改状态")
	}

	// V6 核心：在 SQL WHERE 子句中再次原子校验 user_id 与 status='pending'，防止两个并发请求同时修改同一笔订单
	rowsAffected, err := u.orderRepo.UpdateStatusIfPending(orderID, userID, newStatus)
	if err != nil {
		return nil, errors.New("更新订单状态失败")
	}
	if rowsAffected == 0 { // 说明在刚刚毫秒间已有并发请求抢先完成了状态变更
		return nil, errors.New("订单状态已被更新，请刷新后重试")
	}

	order.Status = newStatus // 同步最新状态到返回对象
	return order, nil
}
