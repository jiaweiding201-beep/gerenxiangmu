// Package entity 定义与 MySQL 数据表一一对应的领域实体（GORM Model）。
package entity

import "time" // 引入标准库时间包，用于记录订单的创建与更新时间

// Order 对应数据库 orders（订单主表），一条记录代表一次完整的下单行为（V2 核心实体）。
// 采用“主表 Order + 明细从表 OrderItem”的一对多拆表设计，避免把商品列表塞进单个字段导致难以统计。
type Order struct {
	ID          uint        `gorm:"primaryKey" json:"id"`                                    // 订单自增主键 ID
	OrderNo     string      `gorm:"type:varchar(40);uniqueIndex;not null" json:"order_no"`   // 业务订单号，加唯一索引防止重复生成
	UserID      uint        `gorm:"not null;index" json:"user_id"`                           // 下单用户 ID，加普通索引加速“查询我的历史订单”
	TotalAmount float64     `gorm:"type:decimal(10,2);not null;default:0" json:"total_amount"` // 订单总金额（由后端根据菜品单价实时累加，防止前端篡改）
	Status      string      `gorm:"type:varchar(20);not null;default:'pending'" json:"status"` // 订单状态：pending（待制作）/ completed（已完成）/ cancelled（已取消）
	Remark      string      `gorm:"type:varchar(200);not null;default:''" json:"remark"`     // 顾客下单备注（如“少辣、不要香菜”）
	Items       []OrderItem `gorm:"foreignKey:OrderID" json:"items"`                         // 一对多关联的订单菜品明细列表，通过 OrderItem.OrderID 关联
	CreatedAt   time.Time   `json:"created_at"`                                              // GORM 自动维护的下单时间
	UpdatedAt   time.Time   `json:"updated_at"`                                              // GORM 自动维护的最近状态更新时间
}

// OrderItem 对应数据库 order_items（订单明细从表），记录某个订单中每一道菜的“购买快照”（V2 核心实体）。
// 关键设计：冗余保存 DishName 和 Price（价格快照），确保日后菜品改名、涨价或删除后，历史订单金额与名称依然准确不变。
type OrderItem struct {
	ID        uint      `gorm:"primaryKey" json:"id"`                            // 订单明细自增主键 ID
	OrderID   uint      `gorm:"not null;index" json:"order_id"`                  // 所属订单主表 ID（外键），加索引加速 Preload 关联查询
	DishID    uint      `gorm:"not null" json:"dish_id"`                         // 关联的原菜品 ID，用于追溯菜品来源
	DishName  string    `gorm:"type:varchar(50);not null" json:"dish_name"`      // 下单瞬间的菜品名称快照
	Price     float64   `gorm:"type:decimal(10,2);not null;default:0" json:"price"` // 下单瞬间的菜品单价快照（防止未来改价影响历史账单）
	Quantity  int       `gorm:"not null;default:1" json:"quantity"`              // 该道菜的购买份数，默认 1 份
	CreatedAt time.Time `json:"created_at"`                                      // 明细记录创建时间
}
