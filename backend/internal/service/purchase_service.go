package service

import (
	"context"
	"errors"
	"scaffold/internal/models"
	"scaffold/internal/models/base"
	"scaffold/internal/request"
	"scaffold/internal/response"
	"scaffold/internal/utils"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrPurchaseEmpty    = errors.New("purchase has no items")
	ErrSupplierNotFound = errors.New("supplier not found")
	ErrInvalidCost      = errors.New("cost price cannot be negative")
	ErrInvalidDate      = errors.New("purchase date must be YYYY-MM-DD")
	ErrPurchaseVoided   = errors.New("purchase already void")
	ErrStockAlreadyUsed = errors.New("cannot void: some of this stock is already sold")
)

type PurchaseService interface {
	GetPurchases(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.PurchaseList, *models.PaginationMetadata, error)
	GetPurchase(ctx context.Context, id int, roleLevel int, branchID int) (*response.PurchaseDetail, error)
	CreatePurchase(ctx context.Context, branchID int, input request.PurchaseRequestCreate) (int, error)
	VoidPurchase(ctx context.Context, id int, roleLevel int, branchID int) error
}

type purchaseservice struct {
	db *gorm.DB
}

func NewPurchaseService(db *gorm.DB) PurchaseService {
	return &purchaseservice{db: db}
}

func (s *purchaseservice) CreatePurchase(ctx context.Context, branchID int, input request.PurchaseRequestCreate) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	if len(input.Items) == 0 {
		return 0, ErrPurchaseEmpty
	}
	if _, err := time.Parse("2006-01-02", input.PurchaseDate); err != nil {
		return 0, ErrInvalidDate
	}

	ids := make([]int, 0, len(input.Items))
	quantities := make(map[int]float64)
	var total float64
	for _, it := range input.Items {
		if it.Qty <= 0 {
			return 0, ErrInvalidQuantity
		}
		if it.CostPrice < 0 {
			return 0, ErrInvalidCost
		}
		ids = append(ids, it.ProductID)
		quantities[it.ProductID] += it.Qty
		total += utils.Round2(it.Qty * it.CostPrice)
	}

	var purchaseID int
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&models.Supplier{}).
			Where("id = ? AND branch_id = ?", input.SupplierID, branchID).
			Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return ErrSupplierNotFound
		}

		tracking, err := utils.IsTracking(ctx, tx, branchID)
		if err != nil {
			return err
		}
		if _, err := utils.LockProducts(tx, branchID, ids); err != nil {
			return err
		}

		purchase := models.Purchase{
			SupplierID:        input.SupplierID,
			PurchaseDate:      input.PurchaseDate,
			Total:             utils.Round2(total),
			ModelBaseBranchID: base.ModelBaseBranchID{BranchID: branchID},
		}
		if err := tx.Create(&purchase).Error; err != nil {
			return err
		}
		purchaseID = purchase.ID

		items := make([]models.PurchaseItem, 0, len(input.Items))
		for _, it := range input.Items {
			items = append(items, models.PurchaseItem{
				PurchaseID: uint(purchase.ID),
				ProductID:  uint(it.ProductID),
				Qty:        it.Qty,
				CostPrice:  it.CostPrice,
			})
		}
		if err := tx.Create(&items).Error; err != nil {
			return err
		}

		// latest cost price is saved in both modes
		for _, it := range input.Items {
			if err := tx.Model(&models.Product{}).Where("id = ?", it.ProductID).
				Update("cost_price", it.CostPrice).Error; err != nil {
				return err
			}
		}

		if !tracking {
			return nil
		}
		for productID, qty := range quantities {
			if err := utils.MoveStock(tx, productID, qty, models.TypeStockMovementIN, refPurchase, &purchaseID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return purchaseID, nil
}

func (s *purchaseservice) query(ctx context.Context) *gorm.DB {
	return s.db.WithContext(ctx).Table("purchases pu").
		Joins("LEFT JOIN suppliers s ON s.id = pu.supplier_id").
		Joins("LEFT JOIN branches b ON b.id = pu.branch_id")
}

const purchaseColumns = `pu.id, pu.supplier_id, s.name AS supplier_name,
	DATE_FORMAT(pu.purchase_date, '%Y-%m-%d') AS purchase_date,
	pu.total, pu.status, pu.branch_id, b.name AS branch_name`

func (s *purchaseservice) GetPurchases(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.PurchaseList, *models.PaginationMetadata, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	var data []response.PurchaseList
	var total int64
	q := s.query(ctx)

	switch roleLevel {
	case models.LevelAdmin:
		if v := ft["branch_id"]; v != "" {
			q = q.Where("pu.branch_id = ?", v)
		}
	case models.LevelManager, models.LevelCashier:
		q = q.Where("pu.branch_id = ?", branchID)
	default:
		return nil, nil, errors.New("forbidden")
	}
	if v := ft["supplier_id"]; v != "" {
		q = q.Where("pu.supplier_id = ?", v)
	}
	if v := ft["date_from"]; v != "" {
		q = q.Where("pu.purchase_date >= ?", v)
	}
	if v := ft["date_to"]; v != "" {
		q = q.Where("pu.purchase_date <= ?", v)
	}

	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}
	err := q.Session(&gorm.Session{}).Select(purchaseColumns).
		Order("pu.id DESC").Offset((pf.Page - 1) * pf.PageSize).Limit(pf.PageSize).
		Scan(&data).Error
	if err != nil {
		return nil, nil, err
	}
	return data, utils.BuildPaginationMeta(pf, total), nil
}

func (s *purchaseservice) GetPurchase(ctx context.Context, id int, roleLevel int, branchID int) (*response.PurchaseDetail, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	q := s.query(ctx).Select(purchaseColumns).Where("pu.id = ?", id)
	if roleLevel != models.LevelAdmin {
		q = q.Where("pu.branch_id = ?", branchID)
	}

	var detail response.PurchaseDetail
	res := q.Scan(&detail.PurchaseList)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	err := s.db.WithContext(ctx).Table("purchase_items pi").
		Select("pi.id, pi.product_id, p.name AS product_name, p.unit, pi.qty, pi.cost_price").
		Joins("JOIN products p ON p.id = pi.product_id").
		Where("pi.purchase_id = ?", id).
		Scan(&detail.Items).Error
	if err != nil {
		return nil, err
	}
	return &detail, nil
}

func (s *purchaseservice) VoidPurchase(ctx context.Context, id int, roleLevel int, branchID int) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := tx.Clauses(clause.Locking{Strength: "UPDATE"})
		if roleLevel != models.LevelAdmin {
			q = q.Where("branch_id = ?", branchID)
		}
		var purchase models.Purchase
		if err := q.First(&purchase, id).Error; err != nil {
			return err
		}
		if purchase.Status == models.StatusPurchaseVOID {
			return ErrPurchaseVoided
		}

		var items []models.PurchaseItem
		if err := tx.Where("purchase_id = ?", purchase.ID).Find(&items).Error; err != nil {
			return err
		}
		ids := make([]int, 0, len(items))
		for _, it := range items {
			ids = append(ids, int(it.ProductID))
		}
		pm, err := utils.LockProducts(tx, purchase.BranchID, ids)
		if err != nil {
			return err
		}

		// take back only the stock this purchase really added
		var moves []models.StockMovement
		if err := tx.Where("reference_type = ? AND reference_id = ? AND type = ?",
			refPurchase, purchase.ID, models.TypeStockMovementIN).Find(&moves).Error; err != nil {
			return err
		}
		for _, m := range moves {
			// one movement per product
			if pm[m.ProductID].StockQty < m.Qty {
				return ErrStockAlreadyUsed
			}
			if err := utils.MoveStock(tx, m.ProductID, -m.Qty, models.TypeStockMovementOUT, refPurchaseVoid, &purchase.ID); err != nil {
				return err
			}
		}

		if err := tx.Model(&models.Purchase{}).Where("id = ?", purchase.ID).
			Update("status", models.StatusPurchaseVOID).Error; err != nil {
			return err
		}

		// restore cost price from the latest purchase that is still valid
		for _, productID := range ids {
			var last models.PurchaseItem
			res := tx.Table("purchase_items pi").Select("pi.*").
				Joins("JOIN purchases pu ON pu.id = pi.purchase_id").
				Where("pi.product_id = ? AND pu.status = ?", productID, models.StatusPurchaseCOMPLETED).
				Order("pu.id DESC, pi.id DESC").Limit(1).Scan(&last)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				continue // no earlier purchase: keep the current cost
			}
			if err := tx.Model(&models.Product{}).Where("id = ?", productID).
				Update("cost_price", last.CostPrice).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

const refPurchaseVoid = "purchase_void"
