package dto

// CreateDishReq 添加菜品接口接收的参数
type CreateDishReq struct {
	Name     string  `json:"name" binding:"required,min=1,max=100"`
	Price    float64 `json:"price" binding:"gte=0"`
	ImageURL string  `json:"image_url"`
	Category string  `json:"category"`
}