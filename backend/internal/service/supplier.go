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

type SupplierService interface {
	GetSupplier(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.Supplier, *models.PaginationMetadata, error)
	AddSupplier(ctx context.Context, input request.SupplierRequestCreate) error
	UpdateSupplier(ctx context.Context, id int, input request.SupplierRequestUpdate) error
}

type supplierservice struct {
	db *gorm.DB
}

func NewSupplierService(db *gorm.DB) SupplierService {
	return &supplierservice{db: db}
}

func (s *supplierservice) GetSupplier(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.Supplier, *models.PaginationMetadata, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	var data []response.Supplier
	var total int64
	offset := (pf.Page - 1) * pf.PageSize
	base := s.db.WithContext(ctx).
		Table("suppliers s").
		Joins("LEFT JOIN branches b ON b.id = s.branch_id")
	switch roleLevel {
	case models.LevelAdmin:
		if v := ft["branch_id"]; v != "" {
			base = base.Where("s.branch_id =?", v)
		}
	case models.LevelManager, models.LevelCashier:
		base = base.Where("s.branch_id =?", branchID)
	default:
		return nil, nil, errors.New("forbidden")
	}
	if v := ft["name"]; v != "" {
		base = base.Where("s.name LIKE ?", "%"+v+"%")
	}
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}
	err := base.Session(&gorm.Session{}).Select(`
	s.id AS id,
	s.name AS name,
	s.phone AS phone,
	s.address AS address,
	s.branch_id AS branch_id,
	b.name AS branch_name
	`).Order("s.id DESC").Offset(offset).Limit(pf.PageSize).Scan(&data).Error
	if err != nil {
		return nil, nil, err
	}
	return data, utils.BuildPaginationMeta(pf, total), nil
}

func (s *supplierservice) AddSupplier(ctx context.Context, input request.SupplierRequestCreate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		newdata := models.Supplier{
			Name:              input.Name,
			Phone:             input.Phone,
			Address:           input.Address,
			ModelBaseBranchID: input.ModelBaseBranchID,
		}
		if err := tx.Create(&newdata).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

func (s *supplierservice) UpdateSupplier(ctx context.Context, id int, input request.SupplierRequestUpdate) error {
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
		result := tx.Model(&models.Supplier{}).Where("id =?", id).Updates(updates)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}
