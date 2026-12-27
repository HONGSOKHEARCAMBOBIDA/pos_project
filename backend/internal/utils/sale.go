package utils

import (
	"context"
	"math"
	"scaffold/internal/models"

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

func MoveStock(tx *gorm.DB, productID int, delta float64, kind models.TypeStockMovement, refType string, refID *int) error {
	if err := tx.Model(&models.Product{}).Where("id = ?", productID).
		Update("stock_qty", gorm.Expr("stock_qty + ?", delta)).Error; err != nil {
		return err
	}
	qty := math.Abs(delta)
	if kind == models.TypeStockMovementADJUST {
		qty = delta // keep the sign for adjustments
	}
	return tx.Create(&models.StockMovement{
		ProductID:     productID,
		Type:          kind,
		ReferenceType: &refType,
		Qty:           qty,
		ReferenceID:   refID,
	}).Error
}
