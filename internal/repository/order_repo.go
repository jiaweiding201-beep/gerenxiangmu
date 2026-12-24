// Package repository 负责直接与 MySQL 数据库交互，封装所有 GORM 持久化操作。
package repository

import (
	"gerenxiangmu/internal/constant" // 引入订单待制作状态常量，用于 V6 条件更新乐观锁
	"gerenxiangmu/internal/entity"   // 引入订单及订单明细实体定义

	"gorm.io/gorm" // 引入 GORM ORM 框架
)

// OrderRepository 封装订单主表与明细从表的数据库访问方法（V2 事务 + V6 乐观锁条件更新）。
type OrderRepository struct {
	db *gorm.DB // 持有的 GORM 数据库连接句柄（底层自带连接池）
}

// NewOrderRepository 构造并返回一个 OrderRepository 实例。
func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// CreateWithItems 使用 MySQL 事务原子写入“订单主表 + 菜品明细从表”（V2 核心）。
// 只要任意一步写入失败，GORM 会自动执行 ROLLBACK 回滚，杜绝“有主单无明细”的脏数据。
func (r *OrderRepository) CreateWithItems(order *entity.Order) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 第一步：仅插入订单主表，使用 Omit("Items") 避免隐式级联，显式掌控写入顺序
		if err := tx.Omit("Items").Create(order).Error; err != nil {
			return err
		}
		// 第二步：将 MySQL 生成的自增主键 order.ID 回填到每条明细的外键字段
		for i := range order.Items {
			order.Items[i].OrderID = order.ID
		}
		// 第三步：单条批量 INSERT 写入所有订单明细
		return tx.Create(&order.Items).Error
	})
}

// ListByUserID 查询指定用户的全部历史订单（按最新下单倒序），并预加载每笔订单下的菜品明细。
func (r *OrderRepository) ListByUserID(userID uint) ([]entity.Order, error) {
	var orders []entity.Order
	err := r.db.
		Preload("Items").             // 预加载 order_items 明细，避免 N+1 查询
		Where("user_id = ?", userID). // 严格按登录用户隔离
		Order("id DESC").             // 最新订单排在最前
		Find(&orders).Error
	return orders, err
}

// FindByID 根据订单主键 ID 查询单笔订单详情（含菜品明细）。
func (r *OrderRepository) FindByID(id uint) (*entity.Order, error) {
	var order entity.Order
	if err := r.db.Preload("Items").First(&order, id).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

// UpdateStatusIfPending 使用数据库条件更新（乐观锁 CAS 思想）原子流转订单状态（V6 并发安全升级）。
// SQL 等价于：UPDATE orders SET status = ? WHERE id = ? AND user_id = ? AND status = 'pending'。
// 返回受影响行数 rowsAffected：若为 1 表示原子流转成功；若为 0 表示并发请求已抢先改完状态，彻底杜绝 TOCTOU 竞态。
func (r *OrderRepository) UpdateStatusIfPending(id uint, userID uint, newStatus string) (int64, error) {
	res := r.db.
		Model(&entity.Order{}).
		Where("id = ? AND user_id = ? AND status = ?", id, userID, constant.OrderStatusPending). // 同时锁定主键、归属人与前置状态
		Update("status", newStatus)
	return res.RowsAffected, res.Error // 返回实际更新行数和错误，由业务层判定是否发生并发冲突
}
