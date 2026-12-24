// Package repository 负责直接与 MySQL 数据库交互，封装所有 GORM 持久化操作。
package repository

import (
	"gerenxiangmu/internal/entity" // 引入菜品数据库实体定义

	"gorm.io/gorm" // 引入 GORM ORM 框架
)

// DishRepository 封装菜品表（dishes）的增删改查数据访问方法。
type DishRepository struct {
	db *gorm.DB // 持有的 GORM 数据库连接句柄
}

// NewDishRepository 构造并返回一个 DishRepository 实例。
func NewDishRepository(db *gorm.DB) *DishRepository {
	return &DishRepository{db: db} // 注入数据库连接并返回仓储实例
}

// ListVisible 查询当前用户可见的菜品列表，支持按分类和名称关键词筛选。
// 可见性规则：游客（userID==0）只能看系统默认菜；已登录用户可看“系统默认菜 + 自己创建的私房菜”。
func (r *DishRepository) ListVisible(userID uint, category, keyword string) ([]entity.Dish, error) {
	query := r.db.Model(&entity.Dish{}) // 基于 dishes 表初始化链式查询构造器
	if userID > 0 {
		query = query.Where("is_default = ? OR user_id = ?", true, userID) // 登录态：系统招牌菜 + 本人私房菜（参数化查询防 SQL 注入）
	} else {
		query = query.Where("is_default = ?", true) // 游客态：仅返回系统默认招牌菜
	}
	if category != "" {
		query = query.Where("category = ?", category) // 若前端指定了分类，叠加精确分类过滤
	}
	if keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%") // 若前端传入搜索词，按菜名模糊匹配（占位符防注入）
	}

	var dishes []entity.Dish // 声明承接查询结果的菜品切片
	// 排序规则：系统默认招牌菜置顶（is_default DESC），同组内按添加先后（id ASC）稳定排序
	err := query.Order("is_default DESC, id ASC").Find(&dishes).Error
	return dishes, err // 返回结果列表与可能的错误
}

// Create 向 dishes 表写入一条新的私房菜记录，写入后 dish.ID 会被自动回填。
func (r *DishRepository) Create(dish *entity.Dish) error {
	return r.db.Create(dish).Error // 执行 INSERT SQL
}

// Update 保存菜品实体的最新修改（V4 编辑私房菜使用）。
func (r *DishRepository) Update(dish *entity.Dish) error {
	return r.db.Save(dish).Error // 根据主键更新该条菜品记录的所有字段并刷新 updated_at
}

// FindByID 按主键 ID 精确查询单条菜品记录。
func (r *DishRepository) FindByID(id uint) (*entity.Dish, error) {
	var dish entity.Dish // 声明目标结构体
	if err := r.db.First(&dish, id).Error; err != nil { // 主键查不到时返回 gorm.ErrRecordNotFound
		return nil, err
	}
	return &dish, nil // 返回查到的菜品指针
}

// DeleteByID 按主键 ID 物理删除指定菜品记录。
func (r *DishRepository) DeleteByID(id uint) error {
	return r.db.Delete(&entity.Dish{}, id).Error // 执行 DELETE FROM dishes WHERE id = ?
}
