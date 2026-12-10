package entity
import "time"

type Dish struct {
	ID uint `gorm:"primaryKey;"  json:"id"`
	//go里uint型变量id // 创建mysql主键id //返回给前端的json名字为id
	Name string `gorm:"type:varchar(50);not null"  json:"name"`
	//创建类型 name 最大50个 不为空 返回前端name
	Price float64 `gorm:"type:decimal(10,2);not null;default:0" json:"price"`
     //如果没有赋值 默认为0
	ImageURL string `gorm:"type:varchar(255);not null;default:''"   json:"image_url"  `
	Category  string    `gorm:"type:varchar(50);not null;default:'主食套餐饭'" json:"category"` // 分类
	IsDefault bool      `gorm:"not null;default:false;index" json:"is_default"`           // true=系统预置菜品，false=用户自建
	UserID    uint      `gorm:"not null;default:0;index" json:"user_id"`                  // 添加者 ID（系统预置菜为 0）
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

