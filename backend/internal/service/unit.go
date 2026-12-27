package service

import (
	"context"
	"scaffold/internal/response"
	"scaffold/internal/utils"

	"gorm.io/gorm"
)

type UnitService interface {
	GetUnit(ctx context.Context) ([]response.Unit, error)
}

type unitservice struct {
	db *gorm.DB
}

func NewUnitService(db *gorm.DB) UnitService {
	return &unitservice{db: db}
}

func (s *unitservice) GetUnit(ctx context.Context) ([]response.Unit, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	var data []response.Unit
	if err := s.db.WithContext(ctx).Find(&data).Error; err != nil {
		return nil, err
	}
	return data, nil
}
