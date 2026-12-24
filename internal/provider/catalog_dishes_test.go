package provider

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf8"

	"gerenxiangmu/internal/entity"
	"gerenxiangmu/internal/pkg"
)

func TestBuildCatalogDishesInvariants(t *testing.T) {
	defaults := buildDefaultDishes()
	defaultNames := make(map[string]bool, len(defaults))
	for _, d := range defaults {
		defaultNames[d.Name] = true
	}

	catalog := buildCatalogDishes()
	if len(catalog) != 80 {
		t.Fatalf("expected 80 catalog dishes, got %d", len(catalog))
	}

	validCategories := map[string]bool{
		"主食套餐饭":   true,
		"鲜蔬":      true,
		"小食":      true,
		"水果 & 酸奶": true,
		"主食 & 粗粮": true,
	}

	seenNames := make(map[string]bool, len(catalog))
	for _, d := range catalog {
		if seenNames[d.Name] {
			t.Errorf("duplicate catalog dish name: %s", d.Name)
		}
		if defaultNames[d.Name] {
			t.Errorf("catalog dish collides with default dish name: %s", d.Name)
		}
		seenNames[d.Name] = true

		if !d.IsDefault || d.UserID != 0 {
			t.Errorf("dish %s must have IsDefault=true and UserID=0", d.Name)
		}
		if !validCategories[d.Category] {
			t.Errorf("dish %s has invalid category: %s", d.Name, d.Category)
		}
		if n := utf8.RuneCountInString(d.Name); n == 0 || n > 50 {
			t.Errorf("dish %s name rune length %d out of range [1,50]", d.Name, n)
		}
		if n := utf8.RuneCountInString(d.Description); n == 0 || n > 255 {
			t.Errorf("dish %s description rune length %d out of range [1,255]", d.Name, n)
		}
		if d.Price <= 0 {
			t.Errorf("dish %s must have positive price, got %.2f", d.Name, d.Price)
		}
		if d.Calories <= 0 || d.Calories > 9999 {
			t.Errorf("dish %s calories %d out of range (0,9999]", d.Name, d.Calories)
		}
		if !pkg.IsSafeImageURL(d.ImageURL) {
			t.Errorf("dish %s image URL failed safety check: %s", d.Name, d.ImageURL)
		}
		diskPath := filepath.Join("..", "..", "web", filepath.FromSlash(d.ImageURL))
		if _, err := os.Stat(diskPath); err != nil {
			t.Errorf("dish %s missing image file %s: %v", d.Name, diskPath, err)
		}

		var ings []entity.Ingredient
		if err := json.Unmarshal([]byte(d.IngredientsJSON), &ings); err != nil || len(ings) < 3 {
			t.Errorf("dish %s invalid or too few ingredients JSON: %s (err=%v)", d.Name, d.IngredientsJSON, err)
		}
		var tags []string
		if err := json.Unmarshal([]byte(d.TagsJSON), &tags); err != nil || len(tags) == 0 {
			t.Errorf("dish %s invalid or empty tags JSON: %s (err=%v)", d.Name, d.TagsJSON, err)
		}
	}
}
