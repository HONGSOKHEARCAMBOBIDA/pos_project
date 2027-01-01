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

type ExchangeRateService interface {
	AddExchangeRate(ctx context.Context, input request.ExchangeRateRequestCreate) error
	GetExchangeRate(ctx context.Context, branchID int) (response.ExchangeRate, error)
}

type exchangerateservice struct {
	db *gorm.DB
}

func NewExchangeRateService(db *gorm.DB) ExchangeRateService {
	return &exchangerateservice{db: db}
}

func (s *exchangerateservice) AddExchangeRate(ctx context.Context, input request.ExchangeRateRequestCreate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		newdata := models.ExchangeRate{
			UsdToKhr:          input.UsdToKhr,
			EffectiveAt:       utils.DateTime(),
			ModelBaseBranchID: input.ModelBaseBranchID,
		}
		if err := tx.Create(&newdata).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

func (s *exchangerateservice) GetExchangeRate(
	ctx context.Context,
	branchID int,
) (response.ExchangeRate, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()

	var data response.ExchangeRate

	err := s.db.WithContext(ctx).
		Where("effective_at <= ?", utils.DateTime()).
		Where("branch_id = ?", branchID).
		Order("effective_at DESC").
		First(&data).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return data, nil
	}
	return data, err
}
