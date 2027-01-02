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

type PaymentService interface {
	GetPayments(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.Payment, *models.PaginationMetadata, error)
}

type paymentservice struct {
	db *gorm.DB
}

func NewPaymentService(db *gorm.DB) PaymentService {
	return &paymentservice{db: db}
}

func (s *paymentservice) GetPayments(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.Payment, *models.PaginationMetadata, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	var data []response.Payment
	var total int64
	offset := (pf.Page - 1) * pf.PageSize

	q := s.db.WithContext(ctx).
		Table("payments p").
		Joins("LEFT JOIN sales s ON s.id = p.sale_id").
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
		q = q.Where("p.paid_at >= ?", v)
	}
	if v := ft["date_to"]; v != "" {
		q = q.Where("p.paid_at < DATE_ADD(?, INTERVAL 1 DAY)", v)
	}
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}
	err := q.Session(&gorm.Session{}).Select(`
    s.id,
    p.sale_id,
    s.invoice_no,
    s.sale_date,
    s.currency,
    s.status,
    s.total,
    s.paid_amount,
	s.change_amount AS change_amount,
    c.name AS customer_name,
    u.name AS cashier_name,
    b.id AS branch_id,
    b.name AS branch_name,
    p.method,
    p.amount,
    p.paid_at,
	p.currency AS payment_currency
		`).
		Order("p.paid_at DESC, p.id DESC").Offset(offset).Limit(pf.PageSize).Scan(&data).Error
	if err != nil {
		return nil, nil, err
	}
	for i := range data {
		data[i].SaleDate = utils.FormatDate(data[i].SaleDate)
		data[i].PaidAt = utils.FormatDate(data[i].PaidAt)
	}
	return data, utils.BuildPaginationMeta(pf, total), nil
}
