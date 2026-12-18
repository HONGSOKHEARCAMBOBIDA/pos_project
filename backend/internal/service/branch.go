package service

import (
	"context"
	"errors"
	"scaffold/internal/models"
	"scaffold/internal/models/base"
	"scaffold/internal/request"
	"scaffold/internal/response"
	"scaffold/internal/utils"

	"gorm.io/gorm"
)

type BranchService interface {
	GetBranch(ctx context.Context, roleLevel int, branchID int) ([]response.Branch, error)
	AddBranch(ctx context.Context, input request.Branch) error
	UpdateBranch(ctx context.Context, id int, input request.BranchRequestUpdate) error
}

type branchservice struct {
	db *gorm.DB
}

func NewBranchService(db *gorm.DB) BranchService {
	return &branchservice{db: db}
}

func (s *branchservice) GetBranch(ctx context.Context, roleLevel int, branchID int) ([]response.Branch, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	query := s.db.WithContext(ctx).Table("branches b").
		Joins("LEFT JOIN users u ON u.branch_id = b.id")

	switch roleLevel {
	case models.LevelAdmin:
	case models.LevelManager, models.LevelCashier:
		if branchID <= 0 {
			return nil, errors.New("no branch found")
		}
		query = query.Where("b.id = ?", branchID) // qualified
	default:
		return nil, errors.New("no data")
	}

	var branches []response.Branch
	if err := query.Select(`
		b.id AS id,
		b.name AS name,
		b.is_active AS is_active,
		COUNT(u.id) AS total_user
	`).Group("b.id").Order("b.id DESC").Scan(&branches).Error; err != nil {
		return nil, err
	}
	return branches, nil
}

func (s *branchservice) AddBranch(ctx context.Context, input request.Branch) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		newdata := models.Branch{
			ModelBaseName:   input.ModelBaseName,
			ModelBaseActive: base.ModelBaseActive{Isactive: true},
		}
		if err := tx.Create(&newdata).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

func (s *branchservice) UpdateBranch(ctx context.Context, id int, input request.BranchRequestUpdate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	updates := map[string]interface{}{}
	if input.ModelBaseName != nil {
		updates["name"] = input.ModelBaseName.Name
	}
	if input.ModelBaseActive != nil {
		updates["is_active"] = input.ModelBaseActive.Isactive
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.Branch{}).Where("id =?", id).Updates(updates)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}
