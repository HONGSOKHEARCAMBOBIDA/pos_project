package service

import (
	"context"
	"errors"
	"fmt"
	"scaffold/internal/models"
	"scaffold/internal/models/base"
	"scaffold/internal/request"
	"scaffold/internal/response"
	"scaffold/internal/utils"

	"gorm.io/gorm"
)

type UserService interface {
	GetRole(ctx context.Context) ([]models.Role, error)
	AddUser(ctx context.Context, input request.UserRequestCreate) error
	UpdateUser(ctx context.Context, id int, input request.UserRequestUpdate) error
	GetUser(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int, userID int) ([]response.User, *models.PaginationMetadata, error)
}

type userservice struct {
	db *gorm.DB
}

func NewUserService(db *gorm.DB) UserService {
	return &userservice{db: db}
}

func (s *userservice) AddUser(ctx context.Context, input request.UserRequestCreate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		newdata := models.User{
			ModelBaseName:     input.ModelBaseName,
			UserName:          input.UserName,
			PasswordHash:      utils.HasPassword("12345678"),
			RoleID:            input.RoleID,
			ModelBaseActive:   base.ModelBaseActive{Isactive: true},
			ModelBaseBranchID: input.ModelBaseBranchID,
		}
		if err := tx.Create(&newdata).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

func (s *userservice) UpdateUser(ctx context.Context, id int, input request.UserRequestUpdate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	updates := map[string]interface{}{}
	if input.ModelBaseName != nil {
		updates["name"] = input.ModelBaseName.Name
	}
	if input.UserName != nil {
		updates["username"] = input.UserName
	}
	if input.RoleID != nil {
		updates["role_id"] = input.RoleID
	}
	if input.ModelBaseActive != nil {
		updates["is_active"] = input.ModelBaseActive.Isactive
	}
	if input.ModelBaseBranchID != nil {
		updates["branch_id"] = input.ModelBaseBranchID.BranchID
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.User{}).Where("id =?", id).Updates(updates)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func (s *userservice) GetUser(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int, userID int) ([]response.User, *models.PaginationMetadata, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	var data []response.User
	var total int64
	offset := (pf.Page - 1) * pf.PageSize
	base := s.db.WithContext(ctx).
		Table("users u").
		Joins("LEFT JOIN roles r ON r.id = u.role_id").
		Joins("LEFT JOIN branches b ON b.id = u.branch_id")
	switch roleLevel {
	case models.LevelAdmin:
		if v := ft["branch_id"]; v != "" {
			base = base.Where("u.branch_id = ?", v)
		}
	case models.LevelManager:
		base = base.Where("u.branch_id = ? AND r.level <= ?", branchID, roleLevel)
	case models.LevelCashier:
		base = base.Where("u.id = ?", userID)
	default:
		return nil, nil, errors.New("forbidden")
	}
	if v := ft["name"]; v != "" {
		base = base.Where("u.name LIKE ?", "%"+v+"%")
	}

	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}
	err := base.Session(&gorm.Session{}).
		Select(`
			u.id AS id,
			u.name AS name,
			u.username AS username,
			u.is_active AS is_active,
			r.id AS role_id,
			r.name AS role_name,
			b.id AS branch_id,
			b.name AS branch_name
		`).
		Order("u.branch_id ASC"). // stable pagination
		Offset(offset).
		Limit(pf.PageSize).
		Scan(&data).Error
	if err != nil {
		return nil, nil, err
	}

	return data, utils.BuildPaginationMeta(pf, total), nil
}

func (s *userservice) GetRole(ctx context.Context) ([]models.Role, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	roles := make([]models.Role, 0)
	if err := s.db.WithContext(ctx).Order("id ASC").Find(&roles).Error; err != nil {
		return nil, fmt.Errorf("get roles: %w", err)
	}

	return roles, nil
}
