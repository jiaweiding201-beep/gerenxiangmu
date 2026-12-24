// Package ai 的 V7 多模态视觉识菜引擎单元测试：验证 Mock 演示引擎稳定性、JSON 清洗与分类白名单收敛。
package ai

import (
	"context"
	"testing"

	"gerenxiangmu/internal/config"
)

// TestMockVisionProvider 验证无 API Key 时自动启用 Mock 引擎并返回完整结构化配料、分类与热量。
func TestMockVisionProvider(t *testing.T) {
	provider := NewVisionProvider(config.AIConfig{Provider: "openai_compatible", APIKey: ""})

	rec, err := provider.RecognizeDish(context.Background(), []byte("fake-bytes"), "image/jpeg", "dish_beef_curry.jpg")
	if err != nil {
		t.Fatalf("Mock 识菜返回意外错误: %v", err)
	}
	if rec.Name == "" || !validCategories[rec.Category] || len(rec.Ingredients) == 0 || rec.Calories <= 0 {
		t.Fatalf("识别结果字段不完整: %+v", rec)
	}
}

// TestExtractJSONAndSanitize 验证大模型输出包裹 Markdown 代码块与非法分类时的自动清洗收敛能力。
func TestExtractJSONAndSanitize(t *testing.T) {
	raw := "```json\n{\"name\":\"宫保鸡丁\",\"category\":\"未知外星菜\",\"calories\":99999}\n```"
	cleaned := extractJSONObject(raw)
	if cleaned[0] != '{' || cleaned[len(cleaned)-1] != '}' {
		t.Fatalf("未能正确剥离 Markdown 代码块: %s", cleaned)
	}

	r := &DishRecognition{Name: "  宫保鸡丁 ", Category: "未知分类", SuggestedPrice: -10, Calories: 99999}
	sanitizeRecognition(r, "test-model")
	if r.Name != "宫保鸡丁" || !validCategories[r.Category] || r.SuggestedPrice <= 0 || r.Calories > 5000 {
		t.Fatalf("安全清洗未生效: %+v", r)
	}
}
