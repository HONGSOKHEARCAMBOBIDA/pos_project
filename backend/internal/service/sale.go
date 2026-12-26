package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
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
	ErrSaleEmpty         = errors.New("sale has no items")
	ErrProductNotFound   = errors.New("product not found")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrInvalidTotal      = errors.New("total cannot be negative")
	ErrCustomerRequired  = errors.New("customer is required for unpaid sale")
	ErrSaleNotPending    = errors.New("sale is not pending")
	ErrSaleAlreadyVoid   = errors.New("sale already void")
	ErrInvalidStockMode  = errors.New("invalid stock mode")
	ErrInvalidQuantity   = errors.New("quantity must be greater than zero")
	ErrInvalidAmount     = errors.New("payment amount must be greater than zero")
)

const (
	refSale     = "sale"
	refSaleVoid = "sale_void"
	refPurchase = "purchase"
	refAdjust   = "adjustment"
)

type SaleService interface {
	GetSales(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.SaleList, *models.PaginationMetadata, error)
	GetSale(ctx context.Context, id int) (*response.SaleDetail, error)
	CreateSale(ctx context.Context, userID int, branchID int, input request.SaleRequestCreate) (int, error)
	AddPayment(ctx context.Context, saleID int, input request.SalePaymentCreate) error
	VoidSale(ctx context.Context, saleID int) error
	AddItems(ctx context.Context, saleID int, input request.SaleItemsAdd) error
}

type saleservice struct {
	db *gorm.DB
}

func NewSaleService(db *gorm.DB) SaleService {
	return &saleservice{db: db}
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func newInvoiceNo() string {
	return fmt.Sprintf("INV-%s-%03d", time.Now().Format("20060102150405"), rand.Intn(1000))
}

func pointsFor(total float64) int { return int(total) }

func addPoints(tx *gorm.DB, customerID *int, pts int) error {
	if customerID == nil || pts <= 0 {
		return nil
	}
	return tx.Model(&models.Customer{}).Where("id = ?", *customerID).
		Update("points", gorm.Expr("COALESCE(points, 0) + ?", pts)).Error
}

func removePoints(tx *gorm.DB, customerID *int, pts int) error {
	if customerID == nil || pts <= 0 {
		return nil
	}
	return tx.Model(&models.Customer{}).Where("id = ?", *customerID).
		Update("points", gorm.Expr("GREATEST(COALESCE(points, 0) - ?, 0)", pts)).Error
}

/* ---------------- stock helpers ---------------- */

func isTracking(ctx context.Context, tx *gorm.DB, branchID int) (bool, error) {
	mode, err := utils.GetSettingValue(ctx, tx, "stock_mode", branchID)
	if err != nil {
		return false, err
	}
	switch models.StockMode(mode) {
	case models.StockTracking:
		return true, nil
	case models.StockDisabled, "":
		return false, nil
	}
	return false, ErrInvalidStockMode
}

// lockProducts loads and locks the branch's products, always in id order.
func lockProducts(tx *gorm.DB, branchID int, ids []int) (map[int]models.Product, error) {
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
			return nil, ErrProductNotFound
		}
	}
	return pm, nil
}

// moveStock changes stock and writes the history row. delta is + for in, - for out.
// Call it inside a transaction.
func moveStock(tx *gorm.DB, productID int, delta float64, kind models.TypeStockMovement, refType string, refID *int) error {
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

/* ---------------- create ---------------- */

func (s *saleservice) CreateSale(ctx context.Context, userID int, branchID int, input request.SaleRequestCreate) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	if len(input.Items) == 0 {
		return 0, ErrSaleEmpty
	}

	var saleID int

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		currency, err := utils.GetSettingValue(ctx, tx, "currency_symbol", branchID)
		if err != nil {
			return err
		}
		tracking, err := isTracking(ctx, tx, branchID)
		if err != nil {
			return err
		}

		ids := make([]int, 0, len(input.Items))
		quantities := make(map[int]float64)
		for _, it := range input.Items {
			if it.Qty <= 0 {
				return ErrInvalidQuantity
			}
			ids = append(ids, it.ProductID)
			quantities[it.ProductID] += it.Qty
		}

		pm, err := lockProducts(tx, branchID, ids)
		if err != nil {
			return err
		}

		if tracking {
			for productID, qty := range quantities {
				if pm[productID].StockQty < qty {
					return ErrInsufficientStock
				}
			}
		}

		var subtotal float64
		items := make([]models.SaleItem, 0, len(input.Items))
		for _, it := range input.Items {
			p := pm[it.ProductID]
			line := math.Max(round2(it.Qty*p.SalePrice-it.Discount), 0)
			subtotal += line
			items = append(items, models.SaleItem{
				ProductID: it.ProductID,
				Qty:       it.Qty,
				UnitPrice: p.SalePrice,
				Discount:  it.Discount,
				LineTotal: line,
			})
		}
		subtotal = round2(subtotal)

		total := round2(subtotal - input.Discount)
		if total < 0 {
			return ErrInvalidTotal
		}

		var paid float64
		for _, p := range input.Payments {
			paid += p.Amount
		}
		paid = round2(paid)

		status := models.StatusSaleCOMPLETED
		change := 0.0
		if paid >= total {
			change = round2(paid - total)
		} else {
			status = models.StatusSalePENDING
			if input.CustomerID == nil {
				return ErrCustomerRequired
			}
		}

		sale := models.Sale{
			InvoiceNo:    newInvoiceNo(),
			CustomerID:   input.CustomerID,
			UserID:       userID,
			SaleDate:     utils.DateTime(),
			Subtotal:     subtotal,
			Discount:     input.Discount,
			Tax:          0,
			Total:        total,
			PaidAmount:   paid,
			ChangeAmount: change,
			Currency:     models.Currency(currency),
			Status:       status,
			ModelBaseBranchID: base.ModelBaseBranchID{
				BranchID: branchID,
			},
		}
		if err := tx.Create(&sale).Error; err != nil {
			return err
		}
		saleID = sale.ID

		for i := range items {
			items[i].SaleID = sale.ID
		}
		if err := tx.Create(&items).Error; err != nil {
			return err
		}

		if tracking {
			for productID, qty := range quantities {
				if err := moveStock(tx, productID, -qty, models.TypeStockMovementOUT, refSale, &saleID); err != nil {
					return err
				}
			}
		}

		if len(input.Payments) > 0 {
			pays := make([]models.Payment, 0, len(input.Payments))
			for _, p := range input.Payments {
				pays = append(pays, models.Payment{
					SaleID: uint(sale.ID),
					Method: p.Method,
					Amount: p.Amount,
					PaidAt: utils.DateTime(),
				})
			}
			if err := tx.Create(&pays).Error; err != nil {
				return err
			}
		}

		if status == models.StatusSaleCOMPLETED {
			return addPoints(tx, input.CustomerID, pointsFor(total))
		}
		return nil
	})

	if err != nil {
		return 0, err
	}
	return saleID, nil
}

/* ---------------- add payment to pending sale ---------------- */

func (s *saleservice) AddPayment(ctx context.Context, saleID int, input request.SalePaymentCreate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	if input.Amount <= 0 {
		return ErrInvalidAmount
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var sale models.Sale
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&sale, saleID).Error; err != nil {
			return err
		}
		if sale.Status != models.StatusSalePENDING {
			return ErrSaleNotPending
		}

		pay := models.Payment{
			SaleID: uint(sale.ID),
			Method: input.Method,
			Amount: input.Amount,
			PaidAt: utils.DateTime(),
		}
		if err := tx.Create(&pay).Error; err != nil {
			return err
		}

		paid := round2(sale.PaidAmount + input.Amount)
		updates := map[string]interface{}{"paid_amount": paid}
		completed := paid >= sale.Total
		if completed {
			updates["status"] = models.StatusSaleCOMPLETED
			updates["change_amount"] = round2(paid - sale.Total)
		}
		if err := tx.Model(&models.Sale{}).Where("id = ?", sale.ID).Updates(updates).Error; err != nil {
			return err
		}
		if completed {
			return addPoints(tx, sale.CustomerID, pointsFor(sale.Total))
		}
		return nil
	})
}

/* ---------------- void ---------------- */

func (s *saleservice) VoidSale(ctx context.Context, saleID int) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var sale models.Sale
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&sale, saleID).Error; err != nil {
			return err
		}
		if sale.Status == models.StatusSaleVOID {
			return ErrSaleAlreadyVoid
		}

		// return only the stock this sale really took
		var moves []models.StockMovement
		if err := tx.Where("reference_type = ? AND reference_id = ? AND type = ?",
			refSale, sale.ID, models.TypeStockMovementOUT).Find(&moves).Error; err != nil {
			return err
		}
		if len(moves) > 0 {
			ids := make([]int, 0, len(moves))
			for _, m := range moves {
				ids = append(ids, m.ProductID)
			}
			if _, err := lockProducts(tx, sale.BranchID, ids); err != nil {
				return err
			}
			for _, m := range moves {
				if err := moveStock(tx, m.ProductID, m.Qty, models.TypeStockMovementIN, refSaleVoid, &sale.ID); err != nil {
					return err
				}
			}
		}

		if sale.Status == models.StatusSaleCOMPLETED {
			if err := removePoints(tx, sale.CustomerID, pointsFor(sale.Total)); err != nil {
				return err
			}
		}
		return tx.Model(&models.Sale{}).Where("id = ?", sale.ID).
			Update("status", models.StatusSaleVOID).Error
	})
}

/* ---------------- read ---------------- */

func (s *saleservice) GetSales(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.SaleList, *models.PaginationMetadata, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	var data []response.SaleList
	var total int64
	offset := (pf.Page - 1) * pf.PageSize

	q := s.db.WithContext(ctx).Table("sales s").
		Joins("LEFT JOIN branches b ON b.id = s.branch_id").
		Joins("LEFT JOIN customers c ON c.id = s.customer_id").
		Joins("LEFT JOIN users u ON u.id = s.user_id")

	switch roleLevel {
	case models.LevelAdmin:
		if v := ft["branch_id"]; v != "" {
			q = q.Where("s.branch_id = ?", v)
		}
	case models.LevelManager, models.LevelCashier:
		q = q.Where("s.branch_id = ?", branchID)
	default:
		return nil, nil, errors.New("forbidden")
	}
	if v := ft["invoice_no"]; v != "" {
		q = q.Where("s.invoice_no LIKE ?", "%"+v+"%")
	}
	if v := ft["status"]; v != "" {
		q = q.Where("s.status = ?", v)
	}
	if v := ft["date_from"]; v != "" {
		q = q.Where("s.sale_date >= ?", v)
	}
	if v := ft["date_to"]; v != "" {
		q = q.Where("s.sale_date <= ?", v)
	}

	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}
	err := q.Session(&gorm.Session{}).Select(`
		s.id, s.invoice_no, s.sale_date, s.total, s.paid_amount, s.currency, s.status,
		c.name AS customer_name,
		u.name AS cashier_name,
		b.id AS branch_id,
		b.name AS branch_name`).
		Order("s.id DESC").Offset(offset).Limit(pf.PageSize).Scan(&data).Error
	if err != nil {
		return nil, nil, err
	}
	for i := range data {
		data[i].SaleDate = utils.FormatDate(data[i].SaleDate)
	}
	return data, utils.BuildPaginationMeta(pf, total), nil
}

func (s *saleservice) GetSale(ctx context.Context, id int) (*response.SaleDetail, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	var detail response.SaleDetail
	res := s.db.WithContext(ctx).Table("sales s").
		Select(`
			s.id, s.invoice_no, s.sale_date, s.total, s.paid_amount, s.currency, s.status,
			s.subtotal, s.discount, s.tax, s.change_amount, s.exchange_rate,
			c.name AS customer_name,
			u.name AS cashier_name`).
		Joins("LEFT JOIN customers c ON c.id = s.customer_id").
		Joins("LEFT JOIN users u ON u.id = s.user_id").
		Where("s.id = ?", id).
		Scan(&detail)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	detail.SaleDate = utils.FormatDate(detail.SaleDate)

	if err := s.db.WithContext(ctx).Table("sale_items si").
		Select("si.id, si.product_id, p.name AS product_name, si.qty, si.unit_price, si.discount, si.line_total").
		Joins("JOIN products p ON p.id = si.product_id").
		Where("si.sale_id = ?", id).
		Scan(&detail.Items).Error; err != nil {
		return nil, err
	}

	if err := s.db.WithContext(ctx).Table("payments").
		Select("id, method, amount, paid_at").
		Where("sale_id = ?", id).Order("id ASC").
		Scan(&detail.Payments).Error; err != nil {
		return nil, err
	}
	for i := range detail.Payments {
		detail.Payments[i].PaidAt = utils.FormatDate(detail.Payments[i].PaidAt)
	}
	return &detail, nil
}

/* ---------------- add items to pending sale ---------------- */

func (s *saleservice) AddItems(ctx context.Context, saleID int, input request.SaleItemsAdd) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	if len(input.Items) == 0 {
		return ErrSaleEmpty
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// same lock as AddPayment/VoidSale, so they can't interleave
		var sale models.Sale
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&sale, saleID).Error; err != nil {
			return err
		}
		if sale.Status != models.StatusSalePENDING {
			return ErrSaleNotPending
		}

		ids := make([]int, 0, len(input.Items))
		quantities := make(map[int]float64)
		for _, it := range input.Items {
			if it.Qty <= 0 {
				return ErrInvalidQuantity
			}
			ids = append(ids, it.ProductID)
			quantities[it.ProductID] += it.Qty
		}

		tracking, err := isTracking(ctx, tx, sale.BranchID)
		if err != nil {
			return err
		}
		pm, err := lockProducts(tx, sale.BranchID, ids)
		if err != nil {
			return err
		}
		if tracking {
			for productID, qty := range quantities {
				if pm[productID].StockQty < qty {
					return ErrInsufficientStock
				}
				if err := moveStock(tx, productID, -qty, models.TypeStockMovementOUT, refSale, &sale.ID); err != nil {
					return err
				}
			}
		}

		// existing lines, keyed by product (so "another coffee" merges into the same line)
		var existing []models.SaleItem
		if err := tx.Where("sale_id = ?", sale.ID).Find(&existing).Error; err != nil {
			return err
		}
		lines := make(map[int]*models.SaleItem, len(existing)+len(input.Items))
		for i := range existing {
			lines[existing[i].ProductID] = &existing[i]
		}

		for _, it := range input.Items {
			if line, found := lines[it.ProductID]; found {
				// keep the ORIGINAL unit price of the existing line
				line.Qty += it.Qty
				line.Discount += it.Discount
				line.LineTotal = math.Max(round2(line.Qty*line.UnitPrice-line.Discount), 0)
				if err := tx.Save(line).Error; err != nil {
					return err
				}
				continue
			}
			p := pm[it.ProductID]
			line := &models.SaleItem{
				SaleID:    sale.ID,
				ProductID: it.ProductID,
				Qty:       it.Qty,
				UnitPrice: p.SalePrice,
				Discount:  it.Discount,
				LineTotal: math.Max(round2(it.Qty*p.SalePrice-it.Discount), 0),
			}
			if err := tx.Create(line).Error; err != nil {
				return err
			}
			lines[it.ProductID] = line
		}

		var subtotal float64
		for _, l := range lines {
			subtotal += l.LineTotal
		}
		subtotal = round2(subtotal)
		total := round2(subtotal - sale.Discount)
		if total < 0 {
			return ErrInvalidTotal
		}
		return tx.Model(&models.Sale{}).Where("id = ?", sale.ID).
			Updates(map[string]interface{}{"subtotal": subtotal, "total": total}).Error
	})
}
