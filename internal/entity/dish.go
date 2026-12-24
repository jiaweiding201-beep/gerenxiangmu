// Package entity 定义与 MySQL 数据表一一对应的领域实体（GORM Model）。
package entity

import (
	"encoding/json" // 引入 JSON 编解码包，将结构化配料和标签序列化存入 MySQL TEXT 字段
	"time"          // 引入时间包，记录菜品创建与修改时间
)

// Ingredient 表示 V7 菜品配料表中的单条结构化食材记录（如 {name: "肥牛卷", amount: "150g"}）。
type Ingredient struct {
	Name   string `json:"name"`   // 食材名称（如“肥牛卷”“洋葱”“温泉蛋”）
	Amount string `json:"amount"` // 估算用量（如“150g”“半个”“1颗”，允许为空）
}

// Dish 对应数据库 dishes（菜品表），聚合了 V1 基础信息、V3 Redis 实时点赞与 V7 AI 配料/营养元数据。
type Dish struct {
	ID              uint         `gorm:"primaryKey" json:"id"`                                      // 菜品自增主键 ID
	Name            string       `gorm:"type:varchar(50);not null" json:"name"`                     // 菜品名称
	Price           float64      `gorm:"type:decimal(10,2);not null;default:0" json:"price"`        // 菜品售价
	ImageURL        string       `gorm:"type:varchar(255);not null;default:''" json:"image_url"`    // 菜品封面图路径（V6 经安全白名单校验）
	Category        string       `gorm:"type:varchar(50);not null;default:'主食套餐饭'" json:"category"` // 所属分类
	Description     string       `gorm:"type:varchar(255);not null;default:''" json:"description"`  // V7：一句话风味简介或做法亮点
	IngredientsJSON string       `gorm:"column:ingredients_json;type:text" json:"-"`                // V7：数据库中持久化存储的配料 JSON 字符串（不直接暴露给前端）
	TagsJSON        string       `gorm:"column:tags_json;type:text" json:"-"`                       // V7：数据库中持久化存储的口味/营养标签 JSON 字符串
	Calories        int          `gorm:"not null;default:0" json:"calories"`                        // V7：AI 估算或手动填写的热量值（单位 kcal，0 表示未填写）
	AIRecognized    bool         `gorm:"not null;default:false" json:"ai_recognized"`               // V7：标识该菜品是否通过 AI 拍照识图辅助录入
	IsDefault       bool         `gorm:"not null;default:false;index" json:"is_default"`            // 是否系统默认招牌菜（true=全局只读可见）
	UserID          uint         `gorm:"not null;default:0;index" json:"user_id"`                   // 创建者用户 ID（默认菜为 0）
	Ingredients     []Ingredient `gorm:"-" json:"ingredients"`                                      // V7 运行时导出字段：前端直接消费的结构化配料数组
	Tags            []string     `gorm:"-" json:"tags"`                                             // V7 运行时导出字段：前端直接消费的口味标签数组
	LikeCount       int64        `gorm:"-" json:"like_count"`                                       // V3 运行时导出字段：来自 Redis Set 的实时点赞总数
	Liked           bool         `gorm:"-" json:"liked"`                                            // V3 运行时导出字段：当前用户是否已点赞
	CreatedAt       time.Time    `json:"created_at"`                                                // 创建时间
	UpdatedAt       time.Time    `json:"updated_at"`                                                // 更新时间
}

// Hydrate 将数据库里的 IngredientsJSON 和 TagsJSON 反序列化填充到内存导出切片，保证 JSON 返回空数组 [] 而非 null（V7）。
func (d *Dish) Hydrate() {
	if d.Ingredients == nil {
		d.Ingredients = []Ingredient{} // 默认初始化为空数组，提升前端消费体验
	}
	if d.IngredientsJSON != "" {
		var parsed []Ingredient
		if err := json.Unmarshal([]byte(d.IngredientsJSON), &parsed); err == nil && parsed != nil {
			d.Ingredients = parsed // 解析成功则填充结构化配料列表
		}
	}

	if d.Tags == nil {
		d.Tags = []string{} // 默认初始化为空数组
	}
	if d.TagsJSON != "" {
		var parsed []string
		if err := json.Unmarshal([]byte(d.TagsJSON), &parsed); err == nil && parsed != nil {
			d.Tags = parsed // 解析成功则填充口味标签列表
		}
	}
}

// SerializeMeta 将内存中的 Ingredients 与 Tags 切片编码回 JSON 字符串，供写入 MySQL 前调用（V7）。
func (d *Dish) SerializeMeta() {
	if len(d.Ingredients) > 0 {
		if b, err := json.Marshal(d.Ingredients); err == nil {
			d.IngredientsJSON = string(b) // 编码结构化配料 JSON
		}
	} else {
		d.IngredientsJSON = "[]" // 无配料时存标准空数组 JSON
	}

	if len(d.Tags) > 0 {
		if b, err := json.Marshal(d.Tags); err == nil {
			d.TagsJSON = string(b) // 编码标签 JSON
		}
	} else {
		d.TagsJSON = "[]" // 无标签时存标准空数组 JSON
	}
}
