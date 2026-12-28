package service

import (
	"context"
	"scaffold/internal/models"
	"scaffold/internal/request"
	"scaffold/internal/utils"

	"gorm.io/gorm"
)

type ProductUnitPriceService interface {
	GetProductUnitPrices(ctx context.Context, productUnitID int) ([]models.ProductUnitPrice, error)
	AddProductUnitPrice(ctx context.Context, input request.ProductUnitPriceRequestCreate) error
	UpdateProductUnitPrice(ctx context.Context, id int, input request.ProductUnitPriceRequestUpdate) error
}

type productunitpriceservice struct {
	db *gorm.DB
}

func NewProductUnitPriceService(db *gorm.DB) ProductUnitPriceService {
	return &productunitpriceservice{db: db}
}

func (s *productunitpriceservice) GetProductUnitPrices(ctx context.Context, productUnitID int) ([]models.ProductUnitPrice, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	prices := []models.ProductUnitPrice{}
	err := s.db.WithContext(ctx).Where("product_unit_id = ?", productUnitID).Find(&prices).Error
	return prices, err
}

func (s *productunitpriceservice) AddProductUnitPrice(ctx context.Context, input request.ProductUnitPriceRequestCreate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		newdata := models.ProductUnitPrice{
			ProductUnitID: input.ProductUnitID,
			PriceType:     input.PriceType,
			Price:         input.Price,
		}
		if err := tx.Create(&newdata).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

func (s *productunitpriceservice) UpdateProductUnitPrice(ctx context.Context, id int, input request.ProductUnitPriceRequestUpdate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	updates := map[string]interface{}{}
	if input.PriceType != nil {
		updates["price_type"] = input.PriceType
	}
	if input.Price != nil {
		updates["price"] = input.Price
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.ProductUnitPrice{}).Where("id =?", id).Updates(updates)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}
