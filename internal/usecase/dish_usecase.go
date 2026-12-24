// Package usecase 负责编排核心业务规则，位于 Controller（接口层）和 Repository（数据层）之间。
package usecase

import (
	"context"       // 引入上下文包，透传请求生命周期到 Redis 调用
	"encoding/json" // 引入 JSON 编解码包，序列化菜品列表缓存
	"errors"        // 引入标准错误包
	"fmt"           // 引入格式化包，拼接 Redis Key
	"math/rand"     // 引入随机数包，给缓存 TTL 增加随机抖动防缓存雪崩
	"sort"          // 引入排序包，对 V7 冰箱食材匹配结果按命中率降序排列
	"strings"       // 引入字符串包，用于空白清理与食材关键词匹配
	"time"          // 引入时间包，设置缓存过期时长

	"gerenxiangmu/internal/constant"   // 引入默认分类等业务常量
	"gerenxiangmu/internal/dto"        // 引入菜品请求/响应 DTO
	"gerenxiangmu/internal/entity"     // 引入菜品与结构化配料实体
	"gerenxiangmu/internal/pkg"        // 引入 V6 安全图片 URL 白名单校验器
	"gerenxiangmu/internal/repository" // 引入 MySQL 菜品仓储

	"github.com/redis/go-redis/v9" // 引入 Redis 客户端，支撑 V3 缓存/点赞/排行与 V6 Lua 原子操作
)

// Redis Key 规范与缓存参数常量。
const (
	dishRankKey        = "kitchen:dish:rank"         // ZSet 热门排行榜 Key：member=dishID, score=点赞总数
	dishListCacheFmt   = "kitchen:dishes:list:%d:%s" // String 菜品列表缓存 Key：按 userID + category 隔离
	dishListPatternFmt = "kitchen:dishes:list:%d:*"  // 清理某用户全部菜品缓存的 SCAN 匹配模式
	dishLikeSetFmt     = "kitchen:dish:likes:%d"     // Set 菜品点赞集合 Key：存储给该菜品点过赞的 userID
	dishCacheBaseTTL   = 10 * time.Minute            // 菜品列表基础 TTL：10 分钟
	dishCacheJitterSec = 120                         // 随机抖动上限：0~120 秒，错峰过期防雪崩
)

// toggleLikeLua 是 V6 升级的 Redis Lua 原子点赞脚本。
// 为什么用 Lua 替代 V3 的三步散装命令（SISMEMBER -> SADD/SREM -> ZINCRBY）？
// 在高并发双击场景下，散装命令可能同时读到“未点赞”导致 ZSet 被多加 1 分而 Set 去重只加 1 次，出现计数漂移。
// 放入 Lua 后，判断、增删 Set、同步更新 ZSet 分值与查询总数在单线程内原子完成，彻底杜绝并发竞态。
// 返回值：切片 [likedFlag(1=已赞/0=已取消), latestCount(最新点赞总数)]。
var toggleLikeLua = redis.NewScript(`
local likeKey = KEYS[1]
local rankKey = KEYS[2]
local userID  = ARGV[1]
local dishID  = ARGV[2]

if redis.call("SISMEMBER", likeKey, userID) == 1 then
    redis.call("SREM", likeKey, userID)           -- 已赞 -> 取消点赞
    local newScore = redis.call("ZINCRBY", rankKey, -1, dishID)
    if tonumber(newScore) <= 0 then
        redis.call("ZREM", rankKey, dishID)       -- 分值归零时顺手清出排行榜，节省内存
    end
    return {0, redis.call("SCARD", likeKey)}
else
    redis.call("SADD", likeKey, userID)           -- 未赞 -> 添加点赞
    redis.call("ZINCRBY", rankKey, 1, dishID)     -- 同步将排行榜热度 +1
    return {1, redis.call("SCARD", likeKey)}
end
`)

// DishUsecase 封装菜品管理（V1/V4）、Redis 缓存/点赞/排行（V3）、安全防越权/Lua 原子化（V6）及配料保存/食材反查（V7）。
type DishUsecase struct {
	dishRepo *repository.DishRepository // MySQL 菜品仓储（数据真源）
	rdb      *redis.Client              // Redis 客户端
}

// NewDishUsecase 构造并返回一个 DishUsecase 实例。
func NewDishUsecase(dishRepo *repository.DishRepository, rdb *redis.Client) *DishUsecase {
	return &DishUsecase{
		dishRepo: dishRepo,
		rdb:      rdb,
	}
}

// buildDishCacheKey 生成“用户 ID + 分类”维度的唯一缓存 Key。
func buildDishCacheKey(userID uint, category string) string {
	if category == "" {
		category = "all"
	}
	return fmt.Sprintf(dishListCacheFmt, userID, category)
}

// clearUserDishCache 使用非阻塞 SCAN 游标批量清理某用户的菜品列表缓存（V6 升级，彻底替换阻塞单线程的 KEYS 命令）。
func (u *DishUsecase) clearUserDishCache(ctx context.Context, userID uint) {
	if u.rdb == nil {
		return
	}
	pattern := fmt.Sprintf(dishListPatternFmt, userID)
	var cursor uint64 // SCAN 游标从 0 开始，回到 0 时代表扫描结束
	for {
		keys, nextCursor, err := u.rdb.Scan(ctx, cursor, pattern, 100).Result() // 每次最多扫描 100 个槽位，不阻塞主线程
		if err != nil {
			return
		}
		if len(keys) > 0 {
			_ = u.rdb.Del(ctx, keys...).Err() // 删除本批命中的失效缓存 Key
		}
		cursor = nextCursor
		if cursor == 0 {
			break // 完整遍历完毕，退出循环
		}
	}
}

// hydrateDishes 批量将数据库中的配料/标签 JSON 还原为内存切片（V7）。
func hydrateDishes(dishes []entity.Dish) {
	for i := range dishes {
		dishes[i].Hydrate()
	}
}

// attachLikeInfo 为菜品列表实时补齐点赞总数（LikeCount）与当前用户点赞态（Liked）。
func (u *DishUsecase) attachLikeInfo(ctx context.Context, userID uint, dishes []entity.Dish) {
	if u.rdb == nil || len(dishes) == 0 {
		return
	}
	for i := range dishes {
		key := fmt.Sprintf(dishLikeSetFmt, dishes[i].ID)
		if cnt, err := u.rdb.SCard(ctx, key).Result(); err == nil {
			dishes[i].LikeCount = cnt
		}
		if userID > 0 {
			if ok, err := u.rdb.SIsMember(ctx, key, userID).Result(); err == nil {
				dishes[i].Liked = ok
			}
		}
	}
}

// ListDishes 获取当前用户可见的菜品列表（V3 Cache-Aside + 随机 TTL 防雪崩 + V7 配料还原）。
func (u *DishUsecase) ListDishes(ctx context.Context, userID uint, category, keyword string) ([]entity.Dish, error) {
	// 带关键词搜索时直查 MySQL（避免为离散搜索词制造大量低命中率缓存）
	if keyword != "" {
		dishes, err := u.dishRepo.ListVisible(userID, category, keyword)
		if err == nil {
			hydrateDishes(dishes)
			u.attachLikeInfo(ctx, userID, dishes)
		}
		return dishes, err
	}

	// 常规列表优先走 Redis 缓存
	cacheKey := buildDishCacheKey(userID, category)
	if u.rdb != nil {
		if cachedJSON, err := u.rdb.Get(ctx, cacheKey).Result(); err == nil && cachedJSON != "" {
			var dishes []entity.Dish
			if jsonErr := json.Unmarshal([]byte(cachedJSON), &dishes); jsonErr == nil {
				hydrateDishes(dishes)                 // 确保配料与标签切片非 nil
				u.attachLikeInfo(ctx, userID, dishes) // 实时叠加最新点赞信息
				return dishes, nil
			}
		}
	}

	// 缓存未命中：回源 MySQL
	dishes, err := u.dishRepo.ListVisible(userID, category, "")
	if err != nil {
		return nil, err
	}
	hydrateDishes(dishes) // 反序列化配料和标签后再写入缓存，下次命中可直接消费

	// 写入 Redis 并附加 0~120 秒随机抖动 TTL 防缓存雪崩
	if u.rdb != nil {
		if data, err := json.Marshal(dishes); err == nil {
			ttl := dishCacheBaseTTL + time.Duration(rand.Intn(dishCacheJitterSec))*time.Second
			_ = u.rdb.Set(ctx, cacheKey, data, ttl).Err()
		}
	}

	u.attachLikeInfo(ctx, userID, dishes)
	return dishes, nil
}

// CreateDish 新增用户私房菜（V6 校验安全图片 URL 防 XSS/SSRF + V7 持久化结构化配料/标签/热量/描述）。
func (u *DishUsecase) CreateDish(ctx context.Context, userID uint, req dto.CreateDishReq) (*entity.Dish, error) {
	imgURL := strings.TrimSpace(req.ImageURL)
	if !pkg.IsSafeImageURL(imgURL) { // V6 核心防线：阻断恶意 javascript: 或含双引号的 XSS 注入链接
		return nil, errors.New("图片链接格式不安全，仅支持本站上传路径或公网 HTTPS 链接")
	}

	category := strings.TrimSpace(req.Category)
	if category == "" {
		category = constant.DefaultCategory
	}

	dish := &entity.Dish{
		Name:         strings.TrimSpace(req.Name),
		Price:        req.Price,
		ImageURL:     imgURL,
		Category:     category,
		Description:  strings.TrimSpace(req.Description),
		Ingredients:  cleanIngredients(req.Ingredients), // V7：清洗并保存结构化配料清单
		Tags:         cleanTags(req.Tags),               // V7：清洗并保存口味标签
		Calories:     req.Calories,                      // V7：估算热量
		AIRecognized: req.AIRecognized,                  // V7：AI 识别来源标识
		IsDefault:    false,
		UserID:       userID,
	}
	dish.SerializeMeta() // 将配料与标签编码为 JSON 存入数据库 TEXT 列

	if err := u.dishRepo.Create(dish); err != nil {
		return nil, errors.New("保存菜品失败")
	}
	dish.Hydrate()
	u.clearUserDishCache(ctx, userID) // Cache-Aside 写策略：更新库后删缓存
	return dish, nil
}

// UpdateDish 编辑用户自己的私房菜（V4 闭环 + V6 URL 安全校验 + V7 配料/热量同步更新）。
func (u *DishUsecase) UpdateDish(ctx context.Context, userID uint, dishID uint, req dto.UpdateDishReq) (*entity.Dish, error) {
	dish, err := u.dishRepo.FindByID(dishID)
	if err != nil {
		return nil, errors.New("菜品不存在")
	}
	if dish.IsDefault {
		return nil, errors.New("系统默认招牌菜不能修改哦")
	}
	if dish.UserID != userID {
		return nil, errors.New("只能修改你自己添加的菜品")
	}

	imgURL := strings.TrimSpace(req.ImageURL)
	if imgURL != "" {
		if !pkg.IsSafeImageURL(imgURL) { // V6 安全校验
			return nil, errors.New("图片链接格式不安全，仅支持本站上传路径或公网 HTTPS 链接")
		}
		dish.ImageURL = imgURL
	}

	dish.Hydrate() // 先还原原有元数据，防止局部更新丢字段
	dish.Name = strings.TrimSpace(req.Name)
	dish.Price = req.Price
	if strings.TrimSpace(req.Category) != "" {
		dish.Category = strings.TrimSpace(req.Category)
	}
	dish.Description = strings.TrimSpace(req.Description)
	if req.Ingredients != nil { // 仅当调用方传入配料数组时更新
		dish.Ingredients = cleanIngredients(req.Ingredients)
	}
	if req.Tags != nil {
		dish.Tags = cleanTags(req.Tags)
	}
	dish.Calories = req.Calories
	dish.SerializeMeta() // 重新编码最新 JSON 准备落库

	if err := u.dishRepo.Update(dish); err != nil {
		return nil, errors.New("更新菜品失败")
	}
	dish.Hydrate()
	u.clearUserDishCache(ctx, userID)
	return dish, nil
}

// DeleteDish 删除用户自己的私房菜，并同步清理缓存、点赞集合和排行榜。
func (u *DishUsecase) DeleteDish(ctx context.Context, userID uint, dishID uint) error {
	dish, err := u.dishRepo.FindByID(dishID)
	if err != nil {
		return errors.New("菜品不存在")
	}
	if dish.IsDefault {
		return errors.New("系统默认招牌菜不能删除哦")
	}
	if dish.UserID != userID {
		return errors.New("只能删除你自己添加的菜品")
	}
	if err := u.dishRepo.DeleteByID(dishID); err != nil {
		return err
	}

	u.clearUserDishCache(ctx, userID)
	if u.rdb != nil {
		_ = u.rdb.Del(ctx, fmt.Sprintf(dishLikeSetFmt, dishID)).Err()
		_ = u.rdb.ZRem(ctx, dishRankKey, fmt.Sprintf("%d", dishID)).Err()
	}
	return nil
}

// ToggleLike 点赞/取消点赞（V6 双升级：防水平越权 IDOR 校验 + Redis Lua 原子脚本防并发计数漂移）。
func (u *DishUsecase) ToggleLike(ctx context.Context, userID uint, dishID uint) (*dto.LikeDishResp, error) {
	dish, err := u.dishRepo.FindByID(dishID)
	if err != nil {
		return nil, errors.New("菜品不存在")
	}
	// V6 防水平越权（IDOR）：禁止用户遍历 ID 给他人私房菜点赞
	if !dish.IsDefault && dish.UserID != userID {
		return nil, errors.New("无权操作他人的私房菜")
	}
	if u.rdb == nil {
		return nil, errors.New("点赞服务暂不可用，请检查 Redis")
	}

	likeSetKey := fmt.Sprintf(dishLikeSetFmt, dishID)
	member := fmt.Sprintf("%d", dishID)

	// V6 核心：使用单次 Redis Lua 脚本原子完成点赞状态翻转与 ZSet 排行榜分数同步
	res, err := toggleLikeLua.Run(ctx, u.rdb, []string{likeSetKey, dishRankKey}, userID, member).Int64Slice()
	if err != nil || len(res) < 2 {
		return nil, errors.New("点赞失败，请检查 Redis")
	}

	return &dto.LikeDishResp{
		DishID:    dishID,
		Liked:     res[0] == 1, // 1=刚点赞成功，0=刚取消点赞
		LikeCount: res[1],      // 原子操作后的最新点赞总数
	}, nil
}

// GetHotRanking 获取热门菜品排行榜 Top N（V6 安全升级：仅返回系统公开招牌菜及当前用户自己的菜，防泄露他人私房菜）。
func (u *DishUsecase) GetHotRanking(ctx context.Context, userID uint, topN int64) ([]dto.RankedDishResp, error) {
	if topN <= 0 || topN > 20 {
		topN = 10
	}
	if u.rdb == nil {
		return []dto.RankedDishResp{}, nil
	}

	// 多取一些候选（topN*3）以便过滤掉其他用户的私密私房菜后仍能凑足前 topN 名
	zs, err := u.rdb.ZRevRangeWithScores(ctx, dishRankKey, 0, topN*3-1).Result()
	if err != nil {
		return nil, errors.New("获取排行榜失败")
	}

	result := make([]dto.RankedDishResp, 0, topN)
	for _, z := range zs {
		if int64(len(result)) >= topN {
			break
		}
		if z.Score <= 0 {
			continue
		}
		var dishID uint
		_, _ = fmt.Sscanf(fmt.Sprint(z.Member), "%d", &dishID)
		dish, err := u.dishRepo.FindByID(dishID)
		if err != nil {
			continue
		}
		// V6 隐私隔离：榜单绝不曝光其他用户的私有私房菜
		if !dish.IsDefault && dish.UserID != userID {
			continue
		}
		result = append(result, dto.RankedDishResp{
			DishID:      dish.ID,
			Name:        dish.Name,
			Price:       dish.Price,
			ImageURL:    dish.ImageURL,
			Category:    dish.Category,
			Description: dish.Description,
			Calories:    dish.Calories,
			LikeCount:   int64(z.Score),
		})
	}
	return result, nil
}

// MatchDishesByIngredients V7 智能延伸：根据用户输入的冰箱现有食材（如“肥牛, 鸡蛋”），从菜单配料库中计算匹配度并推荐菜品。
func (u *DishUsecase) MatchDishesByIngredients(ctx context.Context, userID uint, rawIngredients string) ([]dto.MatchedDishResp, error) {
	// 解析用户输入的逗号/顿号/空格分隔食材关键词列表
	replacer := strings.NewReplacer("，", ",", "、", ",", " ", ",", "\t", ",")
	parts := strings.Split(replacer.Replace(rawIngredients), ",")
	keywords := make([]string, 0, len(parts))
	seen := make(map[string]bool)
	for _, p := range parts {
		kw := strings.ToLower(strings.TrimSpace(p))
		if kw != "" && !seen[kw] {
			seen[kw] = true
			keywords = append(keywords, kw)
		}
	}
	if len(keywords) == 0 {
		return []dto.MatchedDishResp{}, nil
	}

	// 复用可见菜品列表逻辑（自动享受缓存与点赞信息聚合）
	dishes, err := u.ListDishes(ctx, userID, "", "")
	if err != nil {
		return nil, err
	}

	matchedList := make([]dto.MatchedDishResp, 0)
	for _, dish := range dishes {
		matchedIngs := make([]string, 0)
		hitKeywords := make(map[string]bool)

		// 逐一比对菜品结构化配料与菜名是否命中用户冰箱里的食材
		for _, ing := range dish.Ingredients {
			ingLower := strings.ToLower(ing.Name)
			for _, kw := range keywords {
				if strings.Contains(ingLower, kw) || strings.Contains(kw, ingLower) {
					matchedIngs = append(matchedIngs, ing.Name)
					hitKeywords[kw] = true
					break
				}
			}
		}
		// 若菜名本身也直接命中了某个尚未匹配的食材词，也计入命中
		nameLower := strings.ToLower(dish.Name)
		for _, kw := range keywords {
			if !hitKeywords[kw] && strings.Contains(nameLower, kw) {
				matchedIngs = append(matchedIngs, kw)
				hitKeywords[kw] = true
			}
		}

		if len(hitKeywords) == 0 {
			continue // 未命中任何食材则不推荐
		}

		// 计算综合推荐匹配分（同时考量“命中了多少用户手里食材”与“覆盖了该菜品所需配料比例”）
		userRatio := float64(len(hitKeywords)) / float64(len(keywords))
		dishTotal := len(dish.Ingredients)
		if dishTotal == 0 {
			dishTotal = 1
		}
		dishRatio := float64(len(matchedIngs)) / float64(dishTotal)
		if dishRatio > 1 {
			dishRatio = 1
		}
		score := int((userRatio*0.65 + dishRatio*0.35) * 100)
		if score > 100 {
			score = 100
		}

		matchedList = append(matchedList, dto.MatchedDishResp{
			Dish:               dish,
			MatchedIngredients: matchedIngs,
			MatchScore:         score,
		})
	}

	// 按匹配度从高到低排序，同分时按点赞数优先
	sort.Slice(matchedList, func(i, j int) bool {
		if matchedList[i].MatchScore != matchedList[j].MatchScore {
			return matchedList[i].MatchScore > matchedList[j].MatchScore
		}
		return matchedList[i].Dish.LikeCount > matchedList[j].Dish.LikeCount
	})

	return matchedList, nil
}

// cleanIngredients 清洗用户或 AI 提交的结构化配料切片，去除空白项并限制合理上限。
func cleanIngredients(list []entity.Ingredient) []entity.Ingredient {
	out := make([]entity.Ingredient, 0, len(list))
	for _, item := range list {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			continue
		}
		out = append(out, entity.Ingredient{
			Name:   name,
			Amount: strings.TrimSpace(item.Amount),
		})
		if len(out) >= 20 { // 单道菜最多记录 20 项配料，防止恶意超大 JSON 塞库
			break
		}
	}
	return out
}

// cleanTags 清洗口味/营养标签切片，去重、去空并限制上限。
func cleanTags(tags []string) []string {
	out := make([]string, 0, len(tags))
	seen := make(map[string]bool)
	for _, t := range tags {
		trimmed := strings.TrimSpace(t)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		out = append(out, trimmed)
		if len(out) >= 6 { // 单道菜最多 6 个标签
			break
		}
	}
	return out
}
