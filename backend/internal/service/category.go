package service

import (
	"context"
	"scaffold/internal/models"
	"scaffold/internal/request"
	"scaffold/internal/response"
	"scaffold/internal/utils"

	"gorm.io/gorm"
)

type CategoryService interface {
	GetCategory(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, BranchID int) ([]response.Category, *models.PaginationMetadata, error)
	AddCategory(ctx context.Context, input request.CategoryRequest) error
	UpdateCategory(ctx context.Context, id int, input request.CategoryRequestUpdate) error
}

type categoryservice struct {
	db *gorm.DB
}

func NewCategoryService(db *gorm.DB) CategoryService {
	return &categoryservice{db: db}
}

func (s *categoryservice) GetCategory(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, BranchID int) ([]response.Category, *models.PaginationMetadata, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	var category []response.Category
	var total int64
	// offset := (pf.Page - 1) * pf.PageSize
	base := s.db.WithContext(ctx).
		Table("categories c").
		Joins("LEFT JOIN branches b ON b.id = c.branch_id")
	switch roleLevel {
	case models.LevelAdmin:
		if v := ft["branch_id"]; v != "" {
			base = base.Where("c.branch_id =?", v)
		}
	case models.LevelManager, models.LevelCashier:
		base = base.Where("c.branch_id =?", BranchID)
	}
	if v := ft["name"]; v != "" {
		base = base.Where("c.name LIKE ?", "%"+v+"%")
	}
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}
	err := base.Session(&gorm.Session{}).Select(`
		c.id AS id,
		c.name AS name,
		c.branch_id AS branch_id,
		b.name AS branch_name
	`).Order("c.id DESC").Scan(&category).Error
	if err != nil {
		return nil, nil, err
	}
	return category, utils.BuildPaginationMeta(pf, total), nil
}

func (s *categoryservice) AddCategory(ctx context.Context, input request.CategoryRequest) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		newdata := models.Category{
			ModelBaseName:     input.ModelBaseName,
			ModelBaseBranchID: input.ModelBaseBranchID,
		}
		if err := tx.Create(&newdata).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

func (s *categoryservice) UpdateCategory(ctx context.Context, id int, input request.CategoryRequestUpdate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	updates := map[string]interface{}{}
	if input.ModelBaseName != nil {
		updates["name"] = input.ModelBaseName.Name
	}
	if input.ModelBaseBranchID != nil {
		updates["branch_id"] = input.ModelBaseBranchID.BranchID
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.Category{}).Where("id =?", id).Updates(updates)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}
