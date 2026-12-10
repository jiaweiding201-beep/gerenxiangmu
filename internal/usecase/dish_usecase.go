package usecase

import (
	"errors"
	"strings"

	"gerenxiangmu/internal/constant"
	"gerenxiangmu/internal/dto"
	"gerenxiangmu/internal/entity"
	"gerenxiangmu/internal/repository"
)

type DishUsecase struct {
	dishRepo *repository.DishRepository
}

func NewDishUsecase(dishRepo *repository.DishRepository) *DishUsecase {
	return &DishUsecase{dishRepo: dishRepo}
}

func (u *DishUsecase) ListDishes(userID uint, category, keyword string) ([]entity.Dish, error) {
	return u.dishRepo.ListVisible(userID, category, keyword)
}

func (u *DishUsecase) CreateDish(userID uint, req dto.CreateDishReq) (*entity.Dish, error) {
	category := strings.TrimSpace(req.Category)
	if category == "" {
		category = constant.DefaultCategory
	}

	dish := &entity.Dish{
		Name:      strings.TrimSpace(req.Name),
		Price:     req.Price,
		ImageURL:  strings.TrimSpace(req.ImageURL),
		Category:  category,
		IsDefault: false, // 用户自己加的菜，不是系统默认菜
		UserID:    userID,
	}

	if err := u.dishRepo.Create(dish); err != nil {
		return nil, errors.New("保存菜品失败")
	}
	return dish, nil
}

func (u *DishUsecase) DeleteDish(userID uint, dishID uint) error {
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

	return u.dishRepo.DeleteByID(dishID)
}