package service

import (
	"context"
	"errors"
	"scaffold/internal/models"
	"scaffold/internal/request"
	"scaffold/internal/response"
	"scaffold/internal/utils"

	"gorm.io/gorm"
)

type CustomerService interface {
	GetCustomer(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.Customer, *models.PaginationMetadata, error)
	AddCustomer(ctx context.Context, input request.CustomerRequestCreate) error
	UpdateCustomer(ctx context.Context, id int, input request.CustomerRequestUpdate) error
}

type customerservice struct {
	db *gorm.DB
}

func NewCustomerService(db *gorm.DB) CustomerService {
	return &customerservice{db: db}
}

func (s *customerservice) AddCustomer(ctx context.Context, input request.CustomerRequestCreate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		newdata := models.Customer{
			ModelBaseName:     input.ModelBaseName,
			Phone:             input.Phone,
			Address:           input.Address,
			Points:            nil,
			ModelBaseBranchID: input.ModelBaseBranchID,
		}
		if err := tx.Create(&newdata).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

func (s *customerservice) UpdateCustomer(ctx context.Context, id int, input request.CustomerRequestUpdate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	updates := map[string]interface{}{}
	if input.ModelBaseName != nil {
		updates["name"] = input.ModelBaseName.Name
	}
	if input.Phone != nil {
		updates["phone"] = input.Phone
	}
	if input.Address != nil {
		updates["address"] = input.Address
	}
	if input.ModelBaseBranchID != nil {
		updates["branch_id"] = input.ModelBaseBranchID.BranchID
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.Customer{}).Where("id =?", id).Updates(updates)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func (s *customerservice) GetCustomer(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.Customer, *models.PaginationMetadata, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	var data []response.Customer
	var total int64
	offset := (pf.Page - 1) * pf.PageSize
	base := s.db.WithContext(ctx).
		Table("customers c").
		Joins("LEFT JOIN branches b ON b.id = c.branch_id")
	switch roleLevel {
	case models.LevelAdmin:
		if v := ft["branch_id"]; v != "" {
			base = base.Where("c.branch_id =?", v)
		}
	case models.LevelManager, models.LevelCashier:
		base = base.Where("c.branch_id =?", branchID)
	default:
		return nil, nil, errors.New("forbidden")
	}
	if v := ft["name"]; v != "" {
		base = base.Where("u.name LIKE ?", "%"+v+"%")
	}
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}
	err := base.Session(&gorm.Session{}).Select(`
	c.id AS id,
	c.name AS name,
	c.phone AS phone,
	c.address AS address,
	b.id AS branch_id,
	b.name AS branch_name
	`).Order("c.id DESC").Offset(offset).Limit(pf.PageSize).Scan(&data).Error
	if err != nil {
		return nil, nil, err
	}
	return data, utils.BuildPaginationMeta(pf, total), nil
}
