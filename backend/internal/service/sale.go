package service

import (
	"context"
	"errors"
	"scaffold/internal/models"
	"scaffold/internal/models/base"
	"scaffold/internal/request"
	"scaffold/internal/response"
	"scaffold/internal/utils"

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
	ErrInvalidDiscount   = errors.New("invalid discount")
	ErrInvalidPayment    = errors.New("invalid payment")
	ErrCustomerNotFound  = errors.New("customer not found")
	ErrInvalidCurrency   = errors.New("invalid currency")
	ErrInvalidPriceType  = errors.New("invalid price sale")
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
	AddPayment(ctx context.Context, branchID int, saleID int, input request.SalePaymentCreate) error
	VoidSale(ctx context.Context, saleID int) error
	AddItems(ctx context.Context, branchID int, saleID int, input request.SaleItemsAdd) error
	GetSaleDailyReport(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.SaleDailyReport, *models.PaginationMetadata, error)
	GetSaleMonthlyReport(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.SaleDailyReport, *models.PaginationMetadata, error)
	GetSaleYearlyReport(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.SaleDailyReport, *models.PaginationMetadata, error)
	GetSalesPending(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.SaleList, *models.PaginationMetadata, error)
	GetTopSellingProducts(ctx context.Context, ft map[string]string, roleLevel int, branchID int) ([]response.TopSellingProduct, error)
	GetTopRevenueProducts(ctx context.Context, ft map[string]string, roleLevel int, branchID int) ([]response.TopRevenueProduct, error)
	GetTopProfitProducts(ctx context.Context, ft map[string]string, roleLevel int, branchID int) ([]response.TopProfitProduct, error)
	GetTopSellingCategories(ctx context.Context, ft map[string]string, roleLevel int, branchID int) ([]response.TopSellingCategory, error)
	GetSlowSellingProducts(ctx context.Context, ft map[string]string, roleLevel int, branchID int) ([]response.TopSellingProduct, error)
}

type saleservice struct {
	db *gorm.DB
}

func NewSaleService(db *gorm.DB) SaleService {
	return &saleservice{db: db}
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

/* ---------------- create ---------------- */

func (s *saleservice) CreateSale(ctx context.Context, userID int, branchID int, input request.SaleRequestCreate) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	if len(input.Items) == 0 {
		return 0, ErrSaleEmpty
	}
	if input.Discount < 0 {
		return 0, ErrInvalidDiscount
	}

	ids := make([]int, 0, len(input.Items))
	seen := make(map[int]bool)
	for _, it := range input.Items {
		if it.Qty <= 0 {
			return 0, ErrInvalidQuantity
		}
		if it.Discount < 0 {
			return 0, ErrInvalidDiscount
		}
		if !seen[it.ProductID] {
			seen[it.ProductID] = true
			ids = append(ids, it.ProductID)
		}
	}

	for _, p := range input.Payments {
		if p.Amount <= 0 {
			return 0, ErrInvalidPayment
		}
	}

	var saleID int
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if input.CustomerID != nil {
			var count int64
			if err := tx.Model(&models.Customer{}).
				Where("id = ? AND branch_id = ?", *input.CustomerID, branchID).
				Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				return ErrCustomerNotFound
			}
		}

		setting, err := utils.GetSettingValue(ctx, tx, "currency_symbol", branchID)
		if err != nil {
			return err
		}
		currency := models.Currency(setting)
		if currency != "USD" && currency != "KHR" {
			return ErrInvalidCurrency
		}

		exchangeRate, err := utils.GetExchangeRate(ctx, branchID, tx)
		if err != nil {
			return err
		}
		rate := exchangeRate.UsdToKhr

		if _, err := utils.LockProducts(tx, branchID, ids); err != nil {
			return err
		}

		var subtotal float64
		items := make([]models.SaleItem, 0, len(input.Items))
		for _, it := range input.Items {
			priceType := models.PriceType(it.PriceType)
			if priceType == "" {
				priceType = models.PriceTypeSALE
			}
			if priceType != models.PriceTypeSALE && priceType != models.PriceTypeWHOLESALE {
				return ErrInvalidPriceType
			}

			productUnit, err := utils.GetProductUnit(tx, it.ProductID, it.UnitID)
			if err != nil {
				return err
			}
			unitPrice, err := utils.GetUnitPrice(tx, int(productUnit.ID), priceType)
			if err != nil {
				return err
			}
			costPrice, err := utils.GetUnitPrice(tx, int(productUnit.ID), models.PriceTypeCOST)
			if err != nil {
				return err
			}

			gross := utils.Round2(it.Qty * unitPrice)
			if it.Discount > gross {
				return ErrInvalidDiscount
			}
			line := utils.Round2(gross - it.Discount)
			subtotal += line

			items = append(items, models.SaleItem{
				ProductID:     it.ProductID,
				ProductUnitID: productUnit.ID,
				PriceType:     priceType,
				Qty:           it.Qty,
				Factor:        productUnit.Factor,
				BaseQty:       it.Qty * productUnit.Factor,
				UnitPrice:     unitPrice,
				UnitCost:      costPrice,
				Discount:      it.Discount,
				LineTotal:     line,
			})
		}
		subtotal = utils.Round2(subtotal)

		total := utils.Round2(subtotal - input.Discount)
		if total < 0 {
			return ErrInvalidTotal
		}

		// Convert every payment to the sale currency
		var paid float64
		pays := make([]models.Payment, 0, len(input.Payments))
		for _, p := range input.Payments {
			cur := models.Currency(p.Currency)
			value, err := utils.Convert(p.Amount, cur, currency, rate)
			if err != nil {
				return err
			}
			paid += value
			pays = append(pays, models.Payment{
				Method:       p.Method,
				Amount:       p.Amount,
				Currency:     cur,
				ExchangeRate: rate,
				BaseAmount:   value,
				PaidAt:       utils.DateTime(),
			})
		}
		paid = utils.Round2(paid)

		// Not fully paid means debt, which needs a customer
		status := models.StatusSaleCOMPLETED
		change := 0.0
		if paid >= total {
			change = utils.Round2(paid - total)
		} else {
			status = models.StatusSalePENDING
			if input.CustomerID == nil {
				return ErrCustomerRequired
			}
		}

		sale := models.Sale{
			InvoiceNo:         utils.NewInvoiceNo(),
			CustomerID:        input.CustomerID,
			UserID:            userID,
			SaleDate:          utils.DateTime(),
			Subtotal:          subtotal,
			Discount:          input.Discount,
			Total:             total,
			PaidAmount:        paid,
			ChangeAmount:      change,
			Currency:          currency,
			ExchangeRate:      rate,
			Status:            status,
			ModelBaseBranchID: base.ModelBaseBranchID{BranchID: branchID},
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

		// Move stock per line, because one product can be sold in several units
		for _, it := range input.Items {
			if err := utils.MoveStock(tx, it.ProductID, it.UnitID, -it.Qty,
				models.TypeStockMovementOUT, refSale, &saleID, branchID); err != nil {
				return err
			}
		}

		if len(pays) > 0 {
			for i := range pays {
				pays[i].SaleID = uint(sale.ID)
			}
			if err := tx.Create(&pays).Error; err != nil {
				return err
			}
		}

		if status == models.StatusSaleCOMPLETED && input.CustomerID != nil {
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

func (s *saleservice) AddPayment(ctx context.Context, branchID int, saleID int, input request.SalePaymentCreate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	if input.Amount <= 0 {
		return ErrInvalidAmount
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var sale models.Sale
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND branch_id = ?", saleID, branchID).
			First(&sale).Error; err != nil {
			return err
		}
		if sale.Status != models.StatusSalePENDING {
			return ErrSaleNotPending
		}
		cur := models.Currency(input.Currency)
		if cur == "" {
			cur = sale.Currency
		}
		if cur != "USD" && cur != "KHR" {
			return ErrInvalidCurrency
		}

		exchangeRate, err := utils.GetExchangeRate(ctx, branchID, tx)
		if err != nil {
			return err
		}
		rate := exchangeRate.UsdToKhr

		// Convert to the sale currency, not the current setting
		value, err := utils.Convert(input.Amount, cur, sale.Currency, rate)
		if err != nil {
			return err
		}

		pay := models.Payment{
			SaleID:       uint(sale.ID),
			Method:       input.Method,
			Amount:       input.Amount,
			Currency:     cur,
			ExchangeRate: rate,
			BaseAmount:   value,
			PaidAt:       utils.DateTime(),
		}
		if err := tx.Create(&pay).Error; err != nil {
			return err
		}

		paid := utils.Round2(sale.PaidAmount + value)
		completed := paid >= sale.Total

		updates := map[string]interface{}{"paid_amount": paid}
		if completed {
			updates["status"] = models.StatusSaleCOMPLETED
			updates["change_amount"] = utils.Round2(paid - sale.Total)
		}
		if err := tx.Model(&sale).Updates(updates).Error; err != nil {
			return err
		}

		if completed && sale.CustomerID != nil {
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
			if _, err := utils.LockProducts(tx, sale.BranchID, ids); err != nil {
				return err
			}
			for _, m := range moves {
				if err := utils.ReverseStockIn(tx, m, refSaleVoid, models.TypeStockMovementIN); err != nil {
					if errors.Is(err, utils.ErrInsufficientStock) {
						return ErrStockAlreadyUsed
					}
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
		Select(`
		si.id, 
		si.product_id, 
		p.name AS product_name, 
		si.qty, 
		si.unit_price, 
		si.discount, 
		si.line_total,
		u.name AS product_unit_name,
		si.factor AS factor,
		si.base_qty AS base_qty,
		si.price_type AS price_type
		`).
		Joins("JOIN products p ON p.id = si.product_id").
		Joins("LEFT JOIN product_units pu ON pu.id = si.product_unit_id").
		Joins("LEFT JOIN units u ON u.id = pu.unit_id").
		Where("si.sale_id = ?", id).
		Scan(&detail.Items).Error; err != nil {
		return nil, err
	}

	if err := s.db.WithContext(ctx).Table("payments").
		Select("id, method, amount, paid_at,currency").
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
func (s *saleservice) AddItems(ctx context.Context, branchID int, saleID int, input request.SaleItemsAdd) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	if len(input.Items) == 0 {
		return ErrSaleEmpty
	}

	ids := make([]int, 0, len(input.Items))
	seen := make(map[int]bool)
	for _, it := range input.Items {
		if it.Qty <= 0 {
			return ErrInvalidQuantity
		}
		if it.Discount < 0 {
			return ErrInvalidDiscount
		}
		if !seen[it.ProductID] {
			seen[it.ProductID] = true
			ids = append(ids, it.ProductID)
		}
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var sale models.Sale
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND branch_id = ?", saleID, branchID).
			First(&sale).Error; err != nil {
			return err
		}
		if sale.Status != models.StatusSalePENDING {
			return ErrSaleNotPending
		}

		// new prices must be in the same currency as the sale
		setting, err := utils.GetSettingValue(ctx, tx, "currency_symbol", branchID)
		if err != nil {
			return err
		}
		if models.Currency(setting) != sale.Currency {
			return ErrInvalidCurrency
		}

		if _, err := utils.LockProducts(tx, branchID, ids); err != nil {
			return err
		}

		var existing []models.SaleItem
		if err := tx.Where("sale_id = ?", sale.ID).Find(&existing).Error; err != nil {
			return err
		}

		// merge only when the unit AND price type are the same
		type lineKey struct {
			productUnitID any
			priceType     models.PriceType
		}
		lines := make(map[lineKey]*models.SaleItem, len(existing))
		for i := range existing {
			lines[lineKey{existing[i].ProductUnitID, existing[i].PriceType}] = &existing[i]
		}

		for _, it := range input.Items {
			priceType := models.PriceType(it.PriceType)
			if priceType == "" {
				priceType = models.PriceTypeSALE
			}
			if priceType != models.PriceTypeSALE && priceType != models.PriceTypeWHOLESALE {
				return ErrInvalidPriceType
			}

			productUnit, err := utils.GetProductUnit(tx, it.ProductID, it.UnitID)
			if err != nil {
				return err
			}
			costPrice, err := utils.GetUnitPrice(tx, int(productUnit.ID), models.PriceTypeCOST)
			if err != nil {
				return err
			}

			key := lineKey{productUnit.ID, priceType}
			line, found := lines[key]
			if !found {
				unitPrice, err := utils.GetUnitPrice(tx, int(productUnit.ID), priceType)
				if err != nil {
					return err
				}
				line = &models.SaleItem{
					SaleID:        sale.ID,
					ProductID:     it.ProductID,
					ProductUnitID: productUnit.ID,
					PriceType:     priceType,
					Factor:        productUnit.Factor,
					UnitPrice:     unitPrice,
					UnitCost:      costPrice,
				}
				lines[key] = line
			}

			// existing line keeps its original price
			gross := utils.Round2(it.Qty * line.UnitPrice)
			if it.Discount > gross {
				return ErrInvalidDiscount
			}

			// average cost, in case the cost changed since the first add
			newQty := line.Qty + it.Qty
			line.UnitCost = (line.Qty*line.UnitCost + it.Qty*costPrice) / newQty
			line.Qty = newQty
			line.BaseQty += it.Qty * line.Factor
			line.Discount += it.Discount
			line.LineTotal = utils.Round2(line.LineTotal + gross - it.Discount)

			// Save inserts a new line or updates an existing one
			if err := tx.Save(line).Error; err != nil {
				return err
			}

			if err := utils.MoveStock(tx, it.ProductID, it.UnitID, -it.Qty,
				models.TypeStockMovementOUT, refSale, &sale.ID, branchID); err != nil {
				return err
			}
		}

		var subtotal float64
		if err := tx.Model(&models.SaleItem{}).
			Where("sale_id = ?", sale.ID).
			Select("COALESCE(SUM(line_total), 0)").
			Scan(&subtotal).Error; err != nil {
			return err
		}
		subtotal = utils.Round2(subtotal)

		total := utils.Round2(subtotal - sale.Discount)
		if total < 0 {
			return ErrInvalidTotal
		}

		return tx.Model(&sale).
			Updates(map[string]interface{}{"subtotal": subtotal, "total": total}).Error
	})
}

func (s *saleservice) GetSaleDailyReport(
	ctx context.Context,
	pf request.Pagination,
	ft map[string]string,
	roleLevel int,
	branchID int,
) ([]response.SaleDailyReport, *models.PaginationMetadata, error) {

	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	var data []response.SaleDailyReport
	var total int64

	offset := (pf.Page - 1) * pf.PageSize
	q := s.db.WithContext(ctx).
		Table("sales s").
		Joins("LEFT JOIN branches b ON b.id = s.branch_id").
		Where("s.status = ?", "completed")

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

	if v := ft["date_from"]; v != "" {
		q = q.Where("s.sale_date >= ?", v)
	}

	if v := ft["date_to"]; v != "" {
		q = q.Where(
			"s.sale_date < DATE_ADD(?, INTERVAL 1 DAY)",
			v,
		)
	}

	const group = `
        DATE_FORMAT(s.sale_date, '%Y-%m-%d'),
        s.branch_id,
        b.name,
        s.currency
    `

	sub := q.Session(&gorm.Session{}).
		Select("1").
		Group(group)

	if err := s.db.WithContext(ctx).
		Table("(?) AS t", sub).
		Count(&total).Error; err != nil {
		return nil, nil, err
	}

	itemAgg := s.db.WithContext(ctx).
		Table("sale_items").
		Select(`
            sale_id,
            SUM(line_total) AS sales_amount,
            SUM(unit_cost) AS cost_amount
        `).
		Group("sale_id")

	// 6. Join aggregated items
	err := q.Session(&gorm.Session{}).
		Joins(
			"LEFT JOIN (?) AS si ON si.sale_id = s.id",
			itemAgg,
		).
		Select(`
            DATE_FORMAT(s.sale_date, '%Y-%m-%d') AS sale_date,
            s.branch_id,
            b.name AS branch_name,
            s.currency,

            COUNT(s.id) AS total_invoice,

            SUM(s.subtotal) AS subtotal,
            SUM(s.discount) AS discount,
            SUM(s.tax) AS tax,
            SUM(s.total) AS total,
            SUM(s.paid_amount) AS paid_amount,
            SUM(s.change_amount) AS change_amount,

            SUM(GREATEST(s.total - s.paid_amount, 0)) AS due_amount,

            SUM(
                COALESCE(si.sales_amount, 0)
                - COALESCE(si.cost_amount, 0)
            ) AS gross_profit
        `).
		Group(group).
		Order("sale_date DESC, s.branch_id, s.currency").
		Offset(offset).
		Limit(pf.PageSize).
		Scan(&data).Error

	if err != nil {
		return nil, nil, err
	}

	for i := range data {
		data[i].SaleDate = utils.FormatDate(data[i].SaleDate)
	}

	return data, utils.BuildPaginationMeta(pf, total), nil
}

func (s *saleservice) GetSaleMonthlyReport(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.SaleDailyReport, *models.PaginationMetadata, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	var data []response.SaleDailyReport
	var total int64

	offset := (pf.Page - 1) * pf.PageSize
	q := s.db.WithContext(ctx).
		Table("sales s").
		Joins("LEFT JOIN branches b ON b.id = s.branch_id").
		Where("s.status = ?", "completed")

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

	if v := ft["date_from"]; v != "" {
		q = q.Where("s.sale_date >= ?", v)
	}

	if v := ft["date_to"]; v != "" {
		q = q.Where(
			"s.sale_date < DATE_ADD(?, INTERVAL 1 DAY)",
			v,
		)
	}

	const group = `
        DATE_FORMAT(s.sale_date, '%Y-%m'),
        s.branch_id,
        b.name,
        s.currency
    `

	sub := q.Session(&gorm.Session{}).
		Select("1").
		Group(group)

	if err := s.db.WithContext(ctx).
		Table("(?) AS t", sub).
		Count(&total).Error; err != nil {
		return nil, nil, err
	}

	itemAgg := s.db.WithContext(ctx).
		Table("sale_items").
		Select(`
            sale_id,
            SUM(line_total) AS sales_amount,
            SUM(unit_cost) AS cost_amount
        `).
		Group("sale_id")

	// 6. Join aggregated items
	err := q.Session(&gorm.Session{}).
		Joins(
			"LEFT JOIN (?) AS si ON si.sale_id = s.id",
			itemAgg,
		).
		Select(`
            DATE_FORMAT(s.sale_date, '%Y-%m') AS sale_date,
            s.branch_id,
            b.name AS branch_name,
            s.currency,

            COUNT(s.id) AS total_invoice,

            SUM(s.subtotal) AS subtotal,
            SUM(s.discount) AS discount,
            SUM(s.tax) AS tax,
            SUM(s.total) AS total,
            SUM(s.paid_amount) AS paid_amount,
            SUM(s.change_amount) AS change_amount,

            SUM(GREATEST(s.total - s.paid_amount, 0)) AS due_amount,

            SUM(
                COALESCE(si.sales_amount, 0)
                - COALESCE(si.cost_amount, 0)
            ) AS gross_profit
        `).
		Group(group).
		Order("sale_date DESC, s.branch_id, s.currency").
		Offset(offset).
		Limit(pf.PageSize).
		Scan(&data).Error

	if err != nil {
		return nil, nil, err
	}

	for i := range data {
		data[i].SaleDate = utils.FormatDate(data[i].SaleDate)
	}

	return data, utils.BuildPaginationMeta(pf, total), nil
}

func (s *saleservice) GetSalesPending(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.SaleList, *models.PaginationMetadata, error) {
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
	if v := ft["date_from"]; v != "" {
		q = q.Where("s.sale_date >= ?", v)
	}
	if v := ft["date_to"]; v != "" {
		q = q.Where("s.sale_date <= ?", v)
	}

	q = q.Where("s.status =?", models.StatusSalePENDING)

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

func (s *saleservice) GetSaleYearlyReport(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.SaleDailyReport, *models.PaginationMetadata, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	var data []response.SaleDailyReport
	var total int64

	offset := (pf.Page - 1) * pf.PageSize
	q := s.db.WithContext(ctx).
		Table("sales s").
		Joins("LEFT JOIN branches b ON b.id = s.branch_id").
		Where("s.status = ?", "completed")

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

	if v := ft["date_from"]; v != "" {
		q = q.Where("s.sale_date >= ?", v)
	}

	if v := ft["date_to"]; v != "" {
		q = q.Where(
			"s.sale_date < DATE_ADD(?, INTERVAL 1 DAY)",
			v,
		)
	}

	const group = `
        DATE_FORMAT(s.sale_date, '%Y'),
        s.branch_id,
        b.name,
        s.currency
    `

	sub := q.Session(&gorm.Session{}).
		Select("1").
		Group(group)

	if err := s.db.WithContext(ctx).
		Table("(?) AS t", sub).
		Count(&total).Error; err != nil {
		return nil, nil, err
	}

	itemAgg := s.db.WithContext(ctx).
		Table("sale_items").
		Select(`
            sale_id,
            SUM(line_total) AS sales_amount,
            SUM(unit_cost) AS cost_amount
        `).
		Group("sale_id")

	// 6. Join aggregated items
	err := q.Session(&gorm.Session{}).
		Joins(
			"LEFT JOIN (?) AS si ON si.sale_id = s.id",
			itemAgg,
		).
		Select(`
            DATE_FORMAT(s.sale_date, '%Y') AS sale_date,
            s.branch_id,
            b.name AS branch_name,
            s.currency,

            COUNT(s.id) AS total_invoice,

            SUM(s.subtotal) AS subtotal,
            SUM(s.discount) AS discount,
            SUM(s.tax) AS tax,
            SUM(s.total) AS total,
            SUM(s.paid_amount) AS paid_amount,
            SUM(s.change_amount) AS change_amount,

            SUM(GREATEST(s.total - s.paid_amount, 0)) AS due_amount,

            SUM(
                COALESCE(si.sales_amount, 0)
                - COALESCE(si.cost_amount, 0)
            ) AS gross_profit
        `).
		Group(group).
		Order("sale_date DESC, s.branch_id, s.currency").
		Offset(offset).
		Limit(pf.PageSize).
		Scan(&data).Error

	if err != nil {
		return nil, nil, err
	}

	for i := range data {
		data[i].SaleDate = utils.FormatDate(data[i].SaleDate)
	}

	return data, utils.BuildPaginationMeta(pf, total), nil
}

func (s *saleservice) GetTopSellingProducts(ctx context.Context, ft map[string]string, roleLevel int, branchID int) ([]response.TopSellingProduct, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	q := s.db.WithContext(ctx).
		Table("sale_items si").
		Joins("JOIN sales s ON s.id = si.sale_id").
		Joins("LEFT JOIN branches b ON b.id = s.branch_id").
		Joins("JOIN products p ON p.id = si.product_id").
		Joins("LEFT JOIN units u ON u.id = p.base_unit_id").
		Where("s.status = ?", models.StatusSaleCOMPLETED)

	switch roleLevel {
	case models.LevelAdmin:
		if v := ft["branch_id"]; v != "" {
			q = q.Where("s.branch_id = ?", v)
		}
	case models.LevelManager, models.LevelCashier:
		q = q.Where("s.branch_id = ?", branchID)
	default:
		return nil, errors.New("forbidden")
	}

	if v := ft["date_from"]; v != "" {
		q = q.Where("s.sale_date >= ?", v)
	}
	if v := ft["date_to"]; v != "" {
		q = q.Where("s.sale_date < DATE_ADD(?, INTERVAL 1 DAY)", v)
	}

	var data []response.TopSellingProduct
	err := q.Select("p.id AS product_id, p.name AS product_name, SUM(si.base_qty) AS total_qty,b.name AS branch_name,u.name AS product_unit_name").
		Group("p.id, p.name,b.name,u.name").
		Order("total_qty DESC").
		Limit(100).
		Scan(&data).Error

	return data, err
}

func (s *saleservice) saleItemQuery(ctx context.Context, ft map[string]string, roleLevel int, branchID int) (*gorm.DB, error) {
	q := s.db.WithContext(ctx).
		Table("sale_items si").
		Joins("JOIN sales s ON s.id = si.sale_id").
		Joins("LEFT JOIN branches b ON b.id = s.branch_id").
		Joins("JOIN products p ON p.id = si.product_id").
		Joins("LEFT JOIN units u ON u.id = p.base_unit_id").
		Where("s.status = ?", models.StatusSaleCOMPLETED)

	switch roleLevel {
	case models.LevelAdmin:
		if v := ft["branch_id"]; v != "" {
			q = q.Where("s.branch_id = ?", v)
		}
	case models.LevelManager, models.LevelCashier:
		q = q.Where("s.branch_id = ?", branchID)
	default:
		return nil, errors.New("forbidden")
	}

	if v := ft["date_from"]; v != "" {
		q = q.Where("s.sale_date >= ?", v)
	}
	if v := ft["date_to"]; v != "" {
		q = q.Where("s.sale_date < DATE_ADD(?, INTERVAL 1 DAY)", v)
	}
	return q, nil
}

func (s *saleservice) GetTopRevenueProducts(ctx context.Context, ft map[string]string, roleLevel int, branchID int) ([]response.TopRevenueProduct, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	q, err := s.saleItemQuery(ctx, ft, roleLevel, branchID)
	if err != nil {
		return nil, err
	}

	var data []response.TopRevenueProduct
	err = q.Select(`
    p.id AS product_id,
    p.name AS product_name,
	b.name AS branch_name,
    ROUND(SUM(
        COALESCE(si.line_total * s.total / NULLIF(s.subtotal, 0), 0)
    ), 2) AS revenue`).
		Group("p.id, p.name,b.name").
		Order("revenue DESC").
		Limit(100).
		Scan(&data).Error

	return data, err
}

func (s *saleservice) GetTopProfitProducts(
	ctx context.Context,
	ft map[string]string,
	roleLevel int,
	branchID int,
) ([]response.TopProfitProduct, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	q, err := s.saleItemQuery(ctx, ft, roleLevel, branchID)
	if err != nil {
		return nil, err
	}

	var data []response.TopProfitProduct

	err = q.Select(`
        p.id AS product_id,
        p.name AS product_name,
		b.name AS branch_name,
        ROUND(SUM(
            COALESCE(
                si.line_total * s.total / NULLIF(s.subtotal, 0),
                0
            ) - (si.unit_cost * si.qty)
        ), 2) AS profit
    `).
		Group("p.id, p.name,b.name").
		Order("profit DESC").
		Limit(100).
		Scan(&data).Error

	return data, err
}

func (s *saleservice) GetTopSellingCategories(ctx context.Context, ft map[string]string, roleLevel int, branchID int) ([]response.TopSellingCategory, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	q, err := s.saleItemQuery(ctx, ft, roleLevel, branchID)
	if err != nil {
		return nil, err
	}

	var data []response.TopSellingCategory
	err = q.Joins("LEFT JOIN categories c ON c.id = p.category_id").
		Select(`
			COALESCE(c.id, 0) AS category_id,
			COALESCE(c.name, 'Uncategorized') AS category_name,
			b.name AS branch_name,
			u.name AS product_unit_name,
			SUM(si.base_qty) AS total_qty`).
		Group("c.id, c.name,b.name,u.name").
		Order("total_qty DESC").
		Limit(100).
		Scan(&data).Error

	return data, err
}

func (s *saleservice) GetSlowSellingProducts(ctx context.Context, ft map[string]string, roleLevel int, branchID int) ([]response.TopSellingProduct, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	q := s.db.WithContext(ctx).
		Table("sale_items si").
		Joins("JOIN sales s ON s.id = si.sale_id").
		Joins("LEFT JOIN branches b ON b.id = s.branch_id").
		Joins("JOIN products p ON p.id = si.product_id").
		Joins("LEFT JOIN units u ON u.id = p.base_unit_id").
		Where("s.status = ?", models.StatusSaleCOMPLETED)

	switch roleLevel {
	case models.LevelAdmin:
		if v := ft["branch_id"]; v != "" {
			q = q.Where("s.branch_id = ?", v)
		}
	case models.LevelManager, models.LevelCashier:
		q = q.Where("s.branch_id = ?", branchID)
	default:
		return nil, errors.New("forbidden")
	}

	if v := ft["date_from"]; v != "" {
		q = q.Where("s.sale_date >= ?", v)
	}
	if v := ft["date_to"]; v != "" {
		q = q.Where("s.sale_date < DATE_ADD(?, INTERVAL 1 DAY)", v)
	}

	var data []response.TopSellingProduct
	err := q.Select("p.id AS product_id, p.name AS product_name, SUM(si.base_qty) AS total_qty,b.name AS branch_name,u.name AS product_unit_name").
		Group("p.id, p.name,b.name,u.name").
		Order("total_qty ASC").
		Limit(100).
		Scan(&data).Error

	return data, err
}
