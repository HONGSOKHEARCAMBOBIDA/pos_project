package utils

import (
	"context"
	"errors"
	"scaffold/internal/response"

	"gorm.io/gorm"
)

func GetExchangeRate(ctx context.Context, branchID int, s *gorm.DB) (response.ExchangeRate, error) {
	ctx, cancel := context.WithTimeout(ctx, DefaultQueryTimeout)
	defer cancel()

	var data response.ExchangeRate

	err := s.WithContext(ctx).
		Where("effective_at <= ?", DateTime()).
		Where("branch_id = ?", branchID).
		Order("effective_at DESC").
		First(&data).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return data, nil
	}
	return data, err
}
