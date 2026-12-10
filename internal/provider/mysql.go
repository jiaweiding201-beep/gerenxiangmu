package provider

import (
	"fmt"
	"log"

	"gerenxiangmu/internal/config"
	"gerenxiangmu/internal/entity"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// NewMySQL 连接 MySQL、自动建表，并写入系统预置的默认菜品
func NewMySQL(cfg config.MySQLConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("连接 MySQL 失败: %w", err)
	}

	// 自动根据 entity 结构体创建或更新数据表
	if err := db.AutoMigrate(&entity.User{}, &entity.Dish{}); err != nil {
		return nil, fmt.Errorf("自动建表失败: %w", err)
	}

	// 写入默认招牌菜品（只会在数据库里没有默认菜时插入一次）
	if err := seedDefaultDishes(db); err != nil {
		return nil, err
	}

	log.Println("[MySQL] 连接成功并已完成初始化")
	return db, nil
}

// seedDefaultDishes 预置不需要用户添加的默认菜品（以后想加更多默认菜，直接往这里加）
func seedDefaultDishes(db *gorm.DB) error {
	var count int64
	if err := db.Model(&entity.Dish{}).Where("is_default = ?", true).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil // 已经有默认菜了，不重复插入
	}

	defaultDishes := []entity.Dish{
		{
			Name:      "洋葱肥牛饭+温泉蛋",
			Price:     48.00,
			ImageURL:  "/assets/dish_beef_rice.jpg",
			Category:  "主食套餐饭",
			IsDefault: true,
			UserID:    0,
		},
		{
			Name:      "牛肉咖喱饭",
			Price:     58.00,
			ImageURL:  "/assets/dish_beef_curry.jpg",
			Category:  "主食套餐饭",
			IsDefault: true,
			UserID:    0,
		},
		{
			Name:      "鸡肉咖喱饭",
			Price:     48.00,
			ImageURL:  "/assets/dish_chicken_curry.jpg",
			Category:  "主食套餐饭",
			IsDefault: true,
			UserID:    0,
		},
		{
			Name:      "炸酱乌冬面+温泉蛋",
			Price:     38.00,
			ImageURL:  "/assets/dish_udon.jpg",
			Category:  "主食套餐饭",
			IsDefault: true,
			UserID:    0,
		},
		{
			Name:      "番茄炒蛋（少油）",
			Price:     26.00,
			ImageURL:  "/assets/dish_tomato_egg.jpg",
			Category:  "鲜蔬",
			IsDefault: true,
			UserID:    0,
		},
		{
			Name:      "手撕包菜（调味减半）",
			Price:     23.00,
			ImageURL:  "/assets/dish_cabbage.jpg",
			Category:  "鲜蔬",
			IsDefault: true,
			UserID:    0,
		},
	}

	if err := db.Create(&defaultDishes).Error; err != nil {
		return fmt.Errorf("插入默认菜品失败: %w", err)
	}
	log.Printf("[MySQL] 已自动写入 %d 道系统默认菜品\n", len(defaultDishes))
	return nil
}