// Package provider 负责初始化底层基础设施客户端（MySQL、Redis）。
package provider

import (
	"fmt"  // 引入格式化包，拼接 MySQL DSN 连接串与错误上下文
	"log"  // 引入日志包，记录初始化进度
	"time" // 引入时间包，设置连接池最长生命周期

	"gerenxiangmu/internal/config" // 引入 MySQL 配置结构体
	"gerenxiangmu/internal/entity" // 引入需要自动迁移建表的全部实体

	"gorm.io/driver/mysql" // 引入 GORM 官方 MySQL 驱动
	"gorm.io/gorm"         // 引入 GORM ORM 核心库
)

// V5 MySQL 连接池调优参数常量。
const (
	mysqlMaxIdleConns    = 10               // 连接池最大空闲连接数
	mysqlMaxOpenConns    = 50               // 连接池最大打开连接数
	mysqlConnMaxLifetime = 30 * time.Minute // 单条连接最长存活时间（防 wait_timeout 断连）
)

// NewMySQL 初始化 MySQL 连接、配置 V5 连接池、执行表结构迁移（含 V7 配料/热量字段）并幂等初始化默认招牌菜。
func NewMySQL(cfg config.MySQLConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("连接 MySQL 失败: %w", err)
	}

	// V5：配置生产级底层数据库连接池参数
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxIdleConns(mysqlMaxIdleConns)
		sqlDB.SetMaxOpenConns(mysqlMaxOpenConns)
		sqlDB.SetConnMaxLifetime(mysqlConnMaxLifetime)
	}

	// 自动建表与平滑增量加列（兼容旧库自动新增 V7 description / ingredients_json / tags_json / calories / ai_recognized 列）
	if err := db.AutoMigrate(&entity.User{}, &entity.Dish{}, &entity.Order{}, &entity.OrderItem{}); err != nil {
		return nil, fmt.Errorf("自动建表失败: %w", err)
	}

	// 写入或平滑补齐系统默认 6 道招牌菜的 V7 配料、标签与热量元数据
	if err := seedDefaultDishes(db); err != nil {
		return nil, err
	}

	log.Println("[MySQL] 连接成功并已完成初始化")
	return db, nil
}

// buildDefaultDishes 定义系统内置的 6 道招牌菜（含 V7 结构化配料、口味标签、估算热量与一句话简介）。
func buildDefaultDishes() []entity.Dish {
	dishes := []entity.Dish{
		{
			Name:        "洋葱肥牛饭+温泉蛋",
			Price:       48.00,
			ImageURL:    "/assets/dish_beef_rice.jpg",
			Category:    "主食套餐饭",
			Description: "嫩滑肥牛裹满微甜洋葱酱汁，戳破流心温泉蛋拌饭超治愈",
			Ingredients: []entity.Ingredient{
				{Name: "肥牛卷", Amount: "150g"},
				{Name: "洋葱", Amount: "半个"},
				{Name: "温泉蛋", Amount: "1颗"},
				{Name: "米饭", Amount: "1碗"},
			},
			Tags:      []string{"招牌必点", "高蛋白", "下饭"},
			Calories:  635,
			IsDefault: true,
			UserID:    0,
		},
		{
			Name:        "牛肉咖喱饭",
			Price:       58.00,
			ImageURL:    "/assets/dish_beef_curry.jpg",
			Category:    "主食套餐饭",
			Description: "慢炖酥烂牛腩融入日式苹果咖喱，浓郁顺滑层次丰富",
			Ingredients: []entity.Ingredient{
				{Name: "牛腩", Amount: "180g"},
				{Name: "土豆", Amount: "1个"},
				{Name: "胡萝卜", Amount: "半根"},
				{Name: "日式咖喱块", Amount: "2块"},
			},
			Tags:      []string{"浓郁醇厚", "暖胃", "慢炖"},
			Calories:  690,
			IsDefault: true,
			UserID:    0,
		},
		{
			Name:        "鸡肉咖喱饭",
			Price:       48.00,
			ImageURL:    "/assets/dish_chicken_curry.jpg",
			Category:    "主食套餐饭",
			Description: "嫩滑去骨鸡腿肉搭配绵密根茎蔬菜，微甜不腻零负担",
			Ingredients: []entity.Ingredient{
				{Name: "鸡腿肉", Amount: "160g"},
				{Name: "土豆", Amount: "1个"},
				{Name: "洋葱", Amount: "半个"},
				{Name: "日式咖喱块", Amount: "2块"},
			},
			Tags:      []string{"嫩滑多汁", "微甜", "低脂优选"},
			Calories:  580,
			IsDefault: true,
			UserID:    0,
		},
		{
			Name:        "炸酱乌冬面+温泉蛋",
			Price:       38.00,
			ImageURL:    "/assets/dish_udon.jpg",
			Category:    "主食套餐饭",
			Description: "弹牙赞岐乌冬拌上现炒咸香肉酱与流心蛋，每口都挂汁",
			Ingredients: []entity.Ingredient{
				{Name: "赞岐乌冬面", Amount: "200g"},
				{Name: "猪瘦肉末", Amount: "100g"},
				{Name: "温泉蛋", Amount: "1颗"},
				{Name: "黄瓜丝", Amount: "40g"},
			},
			Tags:      []string{"弹牙爽滑", "酱香浓郁", "快手主食"},
			Calories:  560,
			IsDefault: true,
			UserID:    0,
		},
		{
			Name:        "番茄炒蛋（少油）",
			Price:       26.00,
			ImageURL:    "/assets/dish_tomato_egg.jpg",
			Category:    "鲜蔬",
			Description: "沙瓤熟番茄炒出自然酸甜茄汁，滑嫩土鸡蛋少油轻卡",
			Ingredients: []entity.Ingredient{
				{Name: "熟番茄", Amount: "2个"},
				{Name: "土鸡蛋", Amount: "3枚"},
				{Name: "小葱", Amount: "2根"},
			},
			Tags:      []string{"少油轻卡", "酸甜开胃", "国民家常"},
			Calories:  290,
			IsDefault: true,
			UserID:    0,
		},
		{
			Name:        "手撕包菜（调味减半）",
			Price:       23.00,
			ImageURL:    "/assets/dish_cabbage.jpg",
			Category:    "鲜蔬",
			Description: "猛火快炒保留高山包菜清甜爽脆，薄盐调味清爽解腻",
			Ingredients: []entity.Ingredient{
				{Name: "高山包菜", Amount: "300g"},
				{Name: "大蒜", Amount: "4瓣"},
				{Name: "干辣椒", Amount: "2个"},
			},
			Tags:      []string{"清脆解腻", "高膳食纤维", "调味减半"},
			Calories:  180,
			IsDefault: true,
			UserID:    0,
		},
	}

	for i := range dishes {
		dishes[i].SerializeMeta() // 将配料与标签编码为 JSON 准备入库
	}
	return dishes
}

// seedDefaultDishes 首次空库时批量写入 6 道招牌菜；老库升级 V7 时自动为已有默认菜补齐空的配料与热量元数据。
func seedDefaultDishes(db *gorm.DB) error {
	defaults := buildDefaultDishes()

	var existing []entity.Dish
	if err := db.Where("is_default = ?", true).Find(&existing).Error; err != nil {
		return err
	}
	if len(existing) == 0 { // 首次全新部署，直接批量写入 6 道招牌菜
		if err := db.Create(&defaults).Error; err != nil {
			return fmt.Errorf("插入默认菜品失败: %w", err)
		}
		log.Printf("[MySQL] 已自动写入 %d 道系统默认菜品（含 V7 配料与热量）\n", len(defaults))
	} else {
		// 平滑升级兼容：如果老数据库升级到 V7 后默认菜品缺失配料/简介，自动按菜名幂等补全
		metaMap := make(map[string]entity.Dish, len(defaults))
		for _, d := range defaults {
			metaMap[d.Name] = d
		}
		for _, cur := range existing {
			if cur.IngredientsJSON != "" && cur.IngredientsJSON != "[]" && cur.Description != "" {
				continue // 已有完整元数据则跳过
			}
			if tpl, ok := metaMap[cur.Name]; ok {
				_ = db.Model(&entity.Dish{}).Where("id = ?", cur.ID).Updates(map[string]any{
					"description":      tpl.Description,
					"ingredients_json": tpl.IngredientsJSON,
					"tags_json":        tpl.TagsJSON,
					"calories":         tpl.Calories,
				}).Error
			}
		}
	}

	// 按菜名幂等补齐 80 道内置家常菜图目录（不改动原有 6 道招牌菜的 is_default 语义）
	return seedCatalogDishes(db)
}
