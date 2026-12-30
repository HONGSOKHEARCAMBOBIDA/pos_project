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

var ErrStockDisabled = errors.New("stock tracking is disabled for this branch")

/* ---------------- service ---------------- */

type StockService interface {
	GetMovements(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.StockMovement, *models.PaginationMetadata, error)
	AdjustStock(ctx context.Context, branchID int, input request.StockAdjust) error
}

type stockservice struct {
	db *gorm.DB
}

func NewStockService(db *gorm.DB) StockService {
	return &stockservice{db: db}
}

// AdjustStock sets stock to the counted quantity.
func (s *stockservice) AdjustStock(ctx context.Context, branchID int, input request.StockAdjust) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	if input.CountedQty == nil || *input.CountedQty < 0 {
		return ErrInvalidQuantity
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		tracking, err := utils.IsTracking(ctx, tx, branchID)
		if err != nil {
			return err
		}
		if !tracking {
			return ErrStockDisabled
		}
		pm, err := utils.LockProducts(tx, branchID, []int{input.ProductID})
		if err != nil {
			return err
		}
		delta := utils.Round2(*input.CountedQty - pm[input.ProductID].StockQty)
		if delta == 0 {
			return nil
		}
		return nil
		//return utils.MoveStock(tx, input.ProductID, delta, models.TypeStockMovementADJUST, refAdjust, nil)
	})
}

func (s *stockservice) GetMovements(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.StockMovement, *models.PaginationMetadata, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	var data []response.StockMovement
	var total int64

	q := s.db.WithContext(ctx).Table("stock_movements m").
		Joins("JOIN products p ON p.id = m.product_id").
		Joins("LEFT JOIN product_units pu ON pu.id = m.product_unit_id").
		Joins("LEFT JOIN units u ON u.id = pu.unit_id").
		Joins("LEFT JOIN units bu ON bu.id = p.base_unit_id")

	switch roleLevel {
	case models.LevelAdmin:
		if v := ft["branch_id"]; v != "" {
			q = q.Where("p.branch_id = ?", v)
		}
	case models.LevelManager, models.LevelCashier:
		q = q.Where("p.branch_id = ?", branchID)
	default:
		return nil, nil, errors.New("forbidden")
	}
	if v := ft["product_id"]; v != "" {
		q = q.Where("m.product_id = ?", v)
	}
	if v := ft["type"]; v != "" {
		q = q.Where("m.type = ?", v)
	}

	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}
	err := q.Session(&gorm.Session{}).
		Select(
			"m.id, m.product_id, p.name AS product_name, m.type, m.qty, m.reference_type, m.reference_id, m.created_at,u.name AS product_unit_name,m.factor AS factor,m.base_qty AS base_qty,bu.name AS product_base_unit_name").
		Order("m.id DESC").Offset((pf.Page - 1) * pf.PageSize).Limit(pf.PageSize).
		Scan(&data).Error
	if err != nil {
		return nil, nil, err
	}
	for i := range data {
		data[i].CreatedAt = utils.FormatDate(data[i].CreatedAt)
	}
	return data, utils.BuildPaginationMeta(pf, total), nil
}
