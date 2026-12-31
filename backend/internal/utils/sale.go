package utils

import (
	"context"
	"errors"
	"math"
	"scaffold/internal/models"
	"scaffold/internal/models/base"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func IsTracking(ctx context.Context, tx *gorm.DB, branchID int) (bool, error) {
	mode, err := GetSettingValue(ctx, tx, "stock_mode", branchID)
	if err != nil {
		return false, err
	}
	switch models.StockMode(mode) {
	case models.StockTracking:
		return true, nil
	case models.StockDisabled, "":
		return false, nil
	}
	return false, err
}

func LockProducts(tx *gorm.DB, branchID int, ids []int) (map[int]models.Product, error) {
	var products []models.Product
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id IN ? AND branch_id = ?", ids, branchID).
		Order("id ASC").Find(&products).Error
	if err != nil {
		return nil, err
	}
	pm := make(map[int]models.Product, len(products))
	for _, p := range products {
		pm[p.ID] = p
	}
	for _, id := range ids {
		if _, ok := pm[id]; !ok {
			return nil, err
		}
	}
	return pm, nil
}

func MoveStock(tx *gorm.DB, productID, unitID int, delta float64, kind models.TypeStockMovement, refType string, refID *int, branchID int) error {
	if delta == 0 {
		return errors.New("delta must not be zero")
	}

	var productUnit models.ProductUnit
	if err := tx.Where("product_id = ? AND unit_id = ?", productID, unitID).
		First(&productUnit).Error; err != nil {
		return err
	}
	if productUnit.Factor <= 0 {
		return errors.New("invalid unit factor")
	}

	baseQty := productUnit.Factor * delta

	q := tx.Model(&models.Product{}).Where("id = ?", productID)
	if baseQty < 0 {
		q = q.Where("stock_qty >= ?", -baseQty) // checked and updated in one statement
	}
	res := q.Update("stock_qty", gorm.Expr("stock_qty + ?", baseQty))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("product not found or insufficient stock")
	}

	qty := math.Abs(delta)
	if kind == models.TypeStockMovementADJUST {
		qty = delta // keep the sign for adjustments
	}

	return tx.Create(&models.StockMovement{
		ProductID:         productID,
		ProductUnitID:     productUnit.ID,
		Type:              kind,
		ReferenceType:     &refType,
		ReferenceID:       refID,
		Qty:               qty,
		Factor:            productUnit.Factor,
		BaseQty:           baseQty,
		ModelBaseBranchID: base.ModelBaseBranchID{BranchID: branchID},
	}).Error
}

func GetProductUnit(tx *gorm.DB, productID int, unitID int) (models.ProductUnit, error) {
	var productUnit models.ProductUnit

	if err := tx.Where("product_id = ? AND unit_id = ?", productID, unitID).
		First(&productUnit).Error; err != nil {
		return productUnit, err
	}

	return productUnit, nil
}

func GetUnitPrice(tx *gorm.DB, productUnitID int, priceType models.PriceType) (float64, error) {
	var p models.ProductUnitPrice
	if err := tx.Where("product_unit_id = ? AND price_type = ?", productUnitID, priceType).
		First(&p).Error; err != nil {
		return 0, err
	}
	return p.Price, nil
}

var ErrInsufficientStock = errors.New("insufficient stock")

func ReverseStockIn(tx *gorm.DB, m models.StockMovement, refType string, stockType models.TypeStockMovement) error {
	res := tx.Model(&models.Product{}).
		Where("id = ? AND stock_qty >= ?", m.ProductID, m.BaseQty).
		Update("stock_qty", gorm.Expr("stock_qty - ?", m.BaseQty))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrInsufficientStock
	}

	return tx.Create(&models.StockMovement{
		ProductID:         m.ProductID,
		ProductUnitID:     m.ProductUnitID,
		Type:              stockType,
		ReferenceType:     &refType,
		ReferenceID:       m.ReferenceID,
		Qty:               m.Qty,
		Factor:            m.Factor,
		BaseQty:           -m.BaseQty,
		ModelBaseBranchID: base.ModelBaseBranchID{BranchID: m.BranchID},
	}).Error
}
