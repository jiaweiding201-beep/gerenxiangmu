// Package usecase 负责编排核心业务规则，位于 Controller（接口层）和 Repository（数据层）之间。
package usecase

import (
	"context"       // 引入上下文包，控制 AI 模型调用与 Redis 操作超时
	"crypto/sha256" // 引入 SHA-256 哈希包，基于图片二进制内容去重缓存 AI 识别结果
	"encoding/hex"  // 引入十六进制编码，将 SHA-256 字节转为 Redis Key 字符串
	"encoding/json" // 引入 JSON 编解码包，序列化/反序列化缓存中的识别结果
	"errors"        // 引入标准错误包
	"fmt"           // 引入格式化包
	"os"            // 引入操作系统包，保存校验通过的上传图片
	"path/filepath" // 引入路径工具，跨平台拼接落盘文件路径
	"time"          // 引入时间包，计算每日配额 Key（按自然日）与 7 天缓存 TTL

	"gerenxiangmu/internal/ai"     // 引入 V7 视觉模型抽象接口
	"gerenxiangmu/internal/config" // 引入 AI 与上传配置
	"gerenxiangmu/internal/dto"    // 引入 AI 识菜响应 DTO
	"gerenxiangmu/internal/pkg"    // 引入 V6 文件头安全探测与随机文件名工具

	"github.com/redis/go-redis/v9" // 引入 Redis 客户端，实现 SHA-256 内容缓存与用户日配额限流
)

// V7 AI 识菜缓存与成本控制常量。
const (
	aiDishCacheFmt  = "kitchen:ai:dish:%s"       // String 缓存 Key：按图片内容 SHA-256 缓存识别 JSON，同图 0 成本秒回
	aiDishCacheTTL  = 7 * 24 * time.Hour         // 图片识别结果缓存 7 天，大幅降低大模型 API 费用
	aiUserQuotaFmt  = "kitchen:ai:quota:%d:%s"   // String 计数器 Key：记录某用户在某自然日（YYYYMMDD）已使用的识图次数
)

// aiQuotaLua 使用 Redis Lua 原子扣减并检查用户每日 AI 识图配额（防止高并发刷爆 API 账单）。
// 返回值：>= 0 表示扣减成功后的当前已用次数；-1 表示已超当日上限，拒绝本次调用。
var aiQuotaLua = redis.NewScript(`
local current = tonumber(redis.call("GET", KEYS[1]) or "0") -- 读取今日已用次数
local limit = tonumber(ARGV[1])                             -- 读取配置的单日配额上限
if current >= limit then                                    -- 已达上限，直接返回 -1 拦截
    return -1
end
current = redis.call("INCR", KEYS[1])                       -- 原子累加今日已用次数
if current == 1 then                                        -- 当天首次调用时设置 24 小时过期
    redis.call("EXPIRE", KEYS[1], ARGV[2])
end
return current                                              -- 返回更新后的已用次数
`)

// AIUsecase 编排 V7 AI 拍照识菜全流程：安全验图 -> 落盘保存 -> SHA-256 查缓存 -> 扣减用户日配额 -> 调用视觉模型 -> 回填缓存。
type AIUsecase struct {
	provider  ai.VisionProvider // 多模态视觉模型适配器（OpenAI 兼容或本地 Mock）
	rdb       *redis.Client     // Redis 客户端（负责去重缓存与日配额防刷）
	aiCfg     config.AIConfig   // AI 配额与超时配置
	uploadDir string            // 图片保存目录
	maxBytes  int64             // 单张图片最大字节数
}

// NewAIUsecase 构造并返回一个 AIUsecase 实例。
func NewAIUsecase(provider ai.VisionProvider, rdb *redis.Client, aiCfg config.AIConfig, uploadCfg config.UploadConfig) *AIUsecase {
	maxMB := uploadCfg.MaxSizeMB
	if maxMB <= 0 {
		maxMB = 5
	}
	return &AIUsecase{
		provider:  provider,
		rdb:       rdb,
		aiCfg:     aiCfg,
		uploadDir: uploadCfg.Dir,
		maxBytes:  maxMB * 1024 * 1024,
	}
}

// RecognizeAndSaveImage 完成“图片安全校验 + 落盘生成访问路径 + AI 识别菜名/配料/热量”一体化闭环（V7 核心）。
func (u *AIUsecase) RecognizeAndSaveImage(ctx context.Context, userID uint, imgBytes []byte, origFilename string) (*dto.RecognizeDishResp, error) {
	// 第一步（V6 安全防线）：校验体积与真实文件头 Magic Bytes，防止上传恶意文件投喂模型或落盘
	mimeType, safeExt, err := pkg.DetectAndValidateImage(imgBytes, u.maxBytes)
	if err != nil {
		return nil, err
	}

	// 第二步：将合法图片安全落盘到 ./uploads，生成可直接回填菜品表单的站内路径
	if err := os.MkdirAll(u.uploadDir, 0755); err != nil {
		return nil, errors.New("创建上传目录失败")
	}
	filename := pkg.GenerateSafeFilename("dish", safeExt) // 密码学随机文件名，彻底防路径穿越
	savePath := filepath.Join(u.uploadDir, filename)
	if err := os.WriteFile(savePath, imgBytes, 0644); err != nil {
		return nil, errors.New("保存图片失败")
	}
	imageURL := "/uploads/" + filename

	// 第三步（V7 降本提速核心）：对图片内容计算 SHA-256 指纹，命中 Redis 缓存直接 0 Token 秒回
	hashArr := sha256.Sum256(imgBytes)
	imgHash := hex.EncodeToString(hashArr[:])
	cacheKey := fmt.Sprintf(aiDishCacheFmt, imgHash)

	if u.rdb != nil {
		if cachedJSON, err := u.rdb.Get(ctx, cacheKey).Result(); err == nil && cachedJSON != "" {
			var cached ai.DishRecognition
			if jsonErr := json.Unmarshal([]byte(cachedJSON), &cached); jsonErr == nil {
				remain := u.getRemainingQuota(ctx, userID) // 命中缓存不消耗用户当日配额，仅查询剩余额度用于展示
				return buildRecognizeResp(imageURL, &cached, u.provider.Name(), true, remain), nil
			}
		}
	}

	// 第四步（V7 成本安全核心）：未命中缓存，使用 Lua 原子扣减用户今日 AI 识图配额，防刷爆 API 账单
	remainQuota, err := u.consumeDailyQuota(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 第五步：为大模型推理构造独立超时上下文，调用解耦的 VisionProvider 执行识别
	timeoutSec := u.aiCfg.TimeoutSeconds
	if timeoutSec <= 0 {
		timeoutSec = 25
	}
	aiCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
	defer cancel()

	rec, err := u.provider.RecognizeDish(aiCtx, imgBytes, mimeType, origFilename)
	if err != nil {
		return nil, fmt.Errorf("AI 识菜暂不可用（图片已保存，可手动填写）: %w", err)
	}

	// 第六步：将本次识别结果按图片内容哈希写入 Redis（TTL 7 天），相同图片再次识别零延迟零开销
	if u.rdb != nil {
		if b, err := json.Marshal(rec); err == nil {
			_ = u.rdb.Set(ctx, cacheKey, b, aiDishCacheTTL).Err()
		}
	}

	return buildRecognizeResp(imageURL, rec, rec.ProviderName, false, remainQuota), nil
}

// consumeDailyQuota 原子检查并扣减指定用户今日的 1 次 AI 识图配额，返回扣减后的剩余次数。
func (u *AIUsecase) consumeDailyQuota(ctx context.Context, userID uint) (int64, error) {
	limit := u.aiCfg.DailyQuota
	if limit <= 0 {
		limit = 20
	}
	if u.rdb == nil {
		return limit, nil
	}

	quotaKey := fmt.Sprintf(aiUserQuotaFmt, userID, time.Now().Format("20060102"))
	used, err := aiQuotaLua.Run(ctx, u.rdb, []string{quotaKey}, limit, 86400).Int64()
	if err != nil {
		return limit, nil // Redis 异常时降级放行，不阻塞主功能
	}
	if used < 0 { // Lua 返回 -1 代表今日配额已耗尽
		return 0, fmt.Errorf("今日 AI 智能识菜额度（%d 次）已用完，明天再来或直接手动填写吧", limit)
	}
	return limit - used, nil
}

// getRemainingQuota 仅读取指定用户今日剩余 AI 识图次数（不扣减，供命中缓存时返回给前端）。
func (u *AIUsecase) getRemainingQuota(ctx context.Context, userID uint) int64 {
	limit := u.aiCfg.DailyQuota
	if limit <= 0 {
		limit = 20
	}
	if u.rdb == nil {
		return limit
	}
	quotaKey := fmt.Sprintf(aiUserQuotaFmt, userID, time.Now().Format("20060102"))
	used, err := u.rdb.Get(ctx, quotaKey).Int64()
	if err != nil {
		return limit // Key 不存在说明今日尚未使用过
	}
	if used >= limit {
		return 0
	}
	return limit - used
}

// buildRecognizeResp 将内部识别领域结果装配为对外 HTTP JSON 响应结构体。
func buildRecognizeResp(imageURL string, rec *ai.DishRecognition, providerName string, fromCache bool, remain int64) *dto.RecognizeDishResp {
	if providerName == "" {
		providerName = rec.ProviderName
	}
	return &dto.RecognizeDishResp{
		ImageURL:       imageURL,
		Name:           rec.Name,
		Category:       rec.Category,
		SuggestedPrice: rec.SuggestedPrice,
		Description:    rec.Description,
		Ingredients:    rec.Ingredients,
		Tags:           rec.Tags,
		Calories:       rec.Calories,
		Confidence:     rec.Confidence,
		Provider:       providerName,
		FromCache:      fromCache,
		QuotaRemaining: remain,
	}
}
