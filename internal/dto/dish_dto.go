// Package dto 定义 HTTP 接口层的请求入参和响应出参结构体。
package dto

import "gerenxiangmu/internal/entity" // 复用结构化配料 entity.Ingredient 定义

// CreateDishReq 表示新增私房菜接口（POST /api/v1/dishes）的请求体（V7 扩展配料、标签、热量、描述与 AI 标识）。
type CreateDishReq struct {
	Name         string              `json:"name" binding:"required,min=1,max=100"` // 菜品名称：必填，1~100 字符
	Price        float64             `json:"price" binding:"gte=0"`                 // 菜品价格：大于等于 0
	ImageURL     string              `json:"image_url"`                             // 菜品封面图路径（后端 V6 校验安全白名单）
	Category     string              `json:"category"`                              // 菜品分类
	Description  string              `json:"description" binding:"max=255"`         // V7：菜品一句话简介（最长 255 字符）
	Ingredients  []entity.Ingredient `json:"ingredients"`                           // V7：结构化配料清单（食材名 + 用量）
	Tags         []string            `json:"tags"`                                  // V7：口味与营养标签（如“少油”“高蛋白”）
	Calories     int                 `json:"calories" binding:"gte=0,lte=9999"`     // V7：估算热量（kcal，0~9999）
	AIRecognized bool                `json:"ai_recognized"`                         // V7：是否由 AI 识图自动预填生成
}

// UpdateDishReq 表示编辑私房菜接口（PUT /api/v1/dishes/:id）的请求体（V4/V7）。
type UpdateDishReq struct {
	Name        string              `json:"name" binding:"required,min=1,max=100"` // 修改后的菜名
	Price       float64             `json:"price" binding:"gte=0"`                 // 修改后的价格
	ImageURL    string              `json:"image_url"`                             // 修改后的封面图（空则保留原图）
	Category    string              `json:"category"`                              // 修改后的分类（空则保留原分类）
	Description string              `json:"description" binding:"max=255"`         // V7：修改后的简介
	Ingredients []entity.Ingredient `json:"ingredients"`                           // V7：修改后的配料列表（nil 表示不修改，非 nil 覆盖）
	Tags        []string            `json:"tags"`                                  // V7：修改后的口味标签
	Calories    int                 `json:"calories" binding:"gte=0,lte=9999"`     // V7：修改后的热量估算
}

// LikeDishResp 表示点赞/取消点赞接口（POST /api/v1/dishes/:id/like）的响应体（V3/V6）。
type LikeDishResp struct {
	DishID    uint  `json:"dish_id"`    // 被操作的菜品 ID
	Liked     bool  `json:"liked"`      // 操作后的最新点赞状态
	LikeCount int64 `json:"like_count"` // 菜品最新点赞总数
}

// RankedDishResp 表示热门排行榜接口（GET /api/v1/dishes/ranking）的单条菜品响应（V3/V7）。
type RankedDishResp struct {
	DishID      uint    `json:"dish_id"`     // 菜品 ID
	Name        string  `json:"name"`        // 菜品名称
	Price       float64 `json:"price"`       // 菜品售价
	ImageURL    string  `json:"image_url"`   // 菜品封面图
	Category    string  `json:"category"`    // 菜品分类
	Description string  `json:"description"` // V7：一句话风味简介
	Calories    int     `json:"calories"`    // V7：估算热量
	LikeCount   int64   `json:"like_count"`  // 排行榜热度分值（点赞数）
}

// RecognizeDishResp 表示 V7 AI 拍照识菜接口（POST /api/v1/ai/recognize-dish）的完整响应结构体。
// 前端拿到该结果后直接自动回填“添加私房菜”表单，由用户微调确认后落库（Human-in-the-loop 人机协同）。
type RecognizeDishResp struct {
	ImageURL       string              `json:"image_url"`       // 本次上传后已落盘的站内安全图片路径（/uploads/...）
	Name           string              `json:"name"`            // AI 识别出的菜品名称
	Category       string              `json:"category"`        // AI 归类到系统合法分类枚举内的分类名
	SuggestedPrice float64             `json:"suggested_price"` // AI 给出的参考定价（元）
	Description    string              `json:"description"`     // AI 总结的一句话色香味卖点描述
	Ingredients    []entity.Ingredient `json:"ingredients"`     // AI 拆解出的主要食材与参考用量清单
	Tags           []string            `json:"tags"`            // AI 提取的口味/营养标签（最多 4 个）
	Calories       int                 `json:"calories"`        // AI 估算的单份热量（kcal）
	Confidence     float64             `json:"confidence"`      // 识别置信度（0~1）
	Provider       string              `json:"provider"`        // 本次执行识别的模型引擎标识（如 qwen-vl-plus / mock-vision）
	FromCache      bool                `json:"from_cache"`      // 是否命中图片 SHA-256 Redis 缓存（命中则 0 Token 消耗秒回）
	QuotaRemaining int64               `json:"quota_remaining"` // 当前用户今日剩余 AI 识图配额次数
}

// MatchedDishResp 表示 V7 “冰箱食材反查菜谱”接口（GET /api/v1/dishes/match）的单条匹配结果。
type MatchedDishResp struct {
	Dish               entity.Dish `json:"dish"`                // 完整菜品信息（含配料和点赞数）
	MatchedIngredients []string    `json:"matched_ingredients"` // 命中的用户冰箱食材名称列表
	MatchScore         int         `json:"match_score"`         // 匹配度百分比（0~100），用于前端展示推荐指数
}
