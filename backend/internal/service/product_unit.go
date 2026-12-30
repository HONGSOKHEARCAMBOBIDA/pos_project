package service

import (
	"context"
	"scaffold/internal/models"
	"scaffold/internal/request"
	"scaffold/internal/response"
	"scaffold/internal/utils"

	"gorm.io/gorm"
)

type ProductUnitService interface {
	AddProductUnit(ctx context.Context, input request.ProductUnitRequestCreate) error
	UpdateProductUnit(ctx context.Context, id int, input request.ProductUnitRequestUpdate) error
	GetProductUnit(ctx context.Context, id int) ([]response.ProductUnitResponse, error)
}

type productunitservice struct {
	db *gorm.DB
}

func NewProductUnitService(db *gorm.DB) ProductUnitService {
	return &productunitservice{db: db}
}

func (s *productunitservice) AddProductUnit(ctx context.Context, input request.ProductUnitRequestCreate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	items := make([]models.ProductUnit, 0, len(input.Items))
	for _, it := range input.Items {
		items = append(items, models.ProductUnit{
			ProductID: input.ProductID,
			UnitID:    it.UnitID,
			Factor:    it.Factor,
		})
	}
	if err := s.db.WithContext(ctx).Create(&items).Error; err != nil {
		return err
	}
	return nil
}

func (s *productunitservice) UpdateProductUnit(ctx context.Context, id int, input request.ProductUnitRequestUpdate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	updates := map[string]interface{}{}
	if input.UnitID != nil {
		updates["unit_id"] = input.UnitID
	}
	if input.Factor != nil {
		updates["factor"] = input.Factor
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.ProductUnit{}).Where("id =?", id).Updates(updates)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func (s *productunitservice) GetProductUnit(ctx context.Context, id int) ([]response.ProductUnitResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	var data []response.ProductUnitResponse
	err := s.db.WithContext(ctx).
		Table("product_units pu").
		Select(`
			pu.id AS id,
			pu.product_id AS product_id,
			pu.unit_id AS unit_id,
			u.name AS unit_name,
			pu.factor AS factor,
			pb.id AS base_unit_id,
			pb.name AS base_unit_name,
			pp.price AS cost_price
		`).
		Joins("LEFT JOIN units u ON u.id = pu.unit_id").
		Joins("LEFT JOIN products p ON p.id = pu.product_id").
		Joins("LEFT JOIN units pb ON pb.id = p.base_unit_id").
		Joins("LEFT JOIN product_unit_prices pp ON pp.product_unit_id = pu.id AND pp.price_type = ?", models.PriceTypeCOST).
		Where("pu.product_id = ?", id).
		Scan(&data).Error
	if err != nil {
		return nil, err
	}
	var price []models.ProductUnitPrice
	if err := s.db.WithContext(ctx).
		Table("product_unit_prices pp").
		Select(`
			pp.product_unit_id,
			pp.price_type,
			pp.price
		`).Joins("JOIN product_units pu ON pu.id = pp.product_unit_id").
		Where("pu.product_id = ?", id).
		Scan(&price).Error; err != nil {
		return nil, err
	}
	priceMap := map[uint]map[string]float64{}
	for _, pr := range price {
		if priceMap[uint(pr.ProductUnitID)] == nil {
			priceMap[uint(pr.ProductUnitID)] = map[string]float64{}
		}
		priceMap[uint(pr.ProductUnitID)][string(pr.PriceType)] = pr.Price
	}
	for i := range data {
		data[i].Prices = priceMap[uint(data[i].ID)]
	}
	return data, nil
}
