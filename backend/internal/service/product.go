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

type ProductService interface {
	AddProduct(ctx context.Context, input request.ProductRequestCreate) error
	UpdateProduct(ctx context.Context, id int, input request.ProductRequestUpdate) (string, error)
	GetProduct(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.Product, *models.PaginationMetadata, error)
}

type productservice struct {
	db *gorm.DB
}

func NewProductService(db *gorm.DB) ProductService {
	return &productservice{db: db}
}

func (s *productservice) AddProduct(ctx context.Context, input request.ProductRequestCreate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		newdata := models.Product{
			Name:              input.Name,
			Barcode:           input.Barcode,
			CategoryID:        input.CategoryID,
			CostPrice:         input.CostPrice,
			SalePrice:         input.SalePrice,
			StockQty:          input.StockQty,
			MinStock:          input.MinStock,
			Image:             input.Image,
			ModelBaseBranchID: input.ModelBaseBranchID,
			BaseUnitID:        input.BaseUnitID,
		}
		if err := tx.Create(&newdata).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

func (s *productservice) UpdateProduct(ctx context.Context, id int, input request.ProductRequestUpdate) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	var oldImage string

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var p models.Product
		if err := tx.First(&p, id).Error; err != nil {
			return err
		}

		updates := map[string]any{}

		if input.Name != nil {
			updates["name"] = *input.Name
		}
		if input.Barcode != nil {
			updates["barcode"] = *input.Barcode
		}
		if input.CategoryID != nil {
			updates["category_id"] = *input.CategoryID
		}
		if input.CostPrice != nil {
			updates["cost_price"] = *input.CostPrice
		}
		if input.SalePrice != nil {
			updates["sale_price"] = *input.SalePrice
		}
		if input.StockQty != nil {
			updates["stock_qty"] = *input.StockQty
		}
		if input.MinStock != nil {
			updates["min_stock"] = *input.MinStock
		}
		if input.ModelBaseBranchID != nil {
			updates["branch_id"] = input.ModelBaseBranchID.BranchID
		}
		if input.BaseUnitID != nil {
			updates["base_unit_id"] = *input.BaseUnitID
		}

		if input.Image != nil {
			if p.Image != nil {
				oldImage = *p.Image
			}
			if *input.Image == "" {
				updates["image"] = nil // remove
			} else {
				updates["image"] = *input.Image // replace
			}
		}

		if len(updates) == 0 {
			return nil
		}
		return tx.Model(&p).Updates(updates).Error
	})

	if err != nil {
		return "", err
	}
	return oldImage, nil
}

func (s *productservice) GetProduct(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.Product, *models.PaginationMetadata, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	var data []response.Product
	var total int64
	offset := (pf.Page - 1) * pf.PageSize
	base := s.db.WithContext(ctx).Table("products p").
		Joins("LEFT JOIN branches b ON b.id = p.branch_id").
		Joins("LEFT JOIN categories c ON c.id = p.category_id").
		Joins("LEFT JOIN settings s ON s.key =? AND s.branch_id =?", "currency_symbol", branchID).
		Joins("LEFT JOIN units u ON u.id = p.base_unit_id")
	switch roleLevel {
	case models.LevelAdmin:
		if v := ft["branch_id"]; v != "" {
			base = base.Where("p.branch_id =?", v)
		}
	case models.LevelManager, models.LevelCashier:
		base = base.Where("p.branch_id =?", branchID)
	default:
		return nil, nil, errors.New("forbidden")
	}

	if v := ft["name"]; v != "" {
		base = base.Where("p.name LIKE ?", "%"+v+"%")
	}
	if v := ft["category_id"]; v != "" {
		base = base.Where("p.category_id =?", v)
	}
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}

	err := base.Session(&gorm.Session{}).
		Select(`
		p.id AS id,
		p.name AS name,
		p.barcode AS barcode,
		c.id AS category_id,
		c.name AS cateogry_name,
		p.cost_price AS cost_price,
		p.sale_price AS sale_price,
		p.stock_qty AS stock_qty,
		p.min_stock AS min_stock,
		p.image AS image,
		s.value AS currency_symbol,
		b.id AS branch_id,
		b.name AS branch_name,
		p.base_unit_id AS base_unit_id,
		u.name AS base_unit_name
	`).Order("c.id DESC").Offset(offset).Limit(pf.PageSize).Scan(&data).Error
	if err != nil {
		return nil, nil, err
	}
	if len(data) > 0 {
		productIDs := make([]uint, 0, len(data))
		for _, p := range data {
			productIDs = append(productIDs, uint(p.ID))
		}
		var units []response.ProductUnit
		if err := s.db.WithContext(ctx).
			Table("product_units pu").
			Select(`
			pu.id,
			pu.product_id,
			pu.unit_id,
			u.name AS unit_name,
			pu.factor
		`).Joins("JOIN units u ON u.id = pu.unit_id").
			Where("pu.product_id IN ?", productIDs).
			Order("pu.factor").Scan(&units).Error; err != nil {
			return nil, nil, err
		}
		var price []models.ProductUnitPrice
		if err := s.db.WithContext(ctx).
			Table("product_unit_prices pp").
			Select(`
			pp.product_unit_id,
			pp.price_type,
			pp.price
		`).
			Joins("JOIN product_units pu ON pu.id = pp.product_unit_id").
			Where("pu.product_id IN ?", productIDs).
			Scan(&price).Error; err != nil {
			return nil, nil, err
		}
		priceMap := map[uint]map[string]float64{}
		for _, pr := range price {
			if priceMap[uint(pr.ProductUnitID)] == nil {
				priceMap[uint(pr.ProductUnitID)] = map[string]float64{}
			}
			priceMap[uint(pr.ProductUnitID)][string(pr.PriceType)] = pr.Price
		}
		unitMap := map[uint][]response.ProductUnit{}
		for _, u := range units {
			u.Prices = priceMap[u.ID]
			unitMap[u.ProductID] = append(unitMap[u.ProductID], u)
		}

		for i := range data {
			data[i].Units = unitMap[uint(data[i].ID)]
		}
	}
	return data, utils.BuildPaginationMeta(pf, total), nil
}
