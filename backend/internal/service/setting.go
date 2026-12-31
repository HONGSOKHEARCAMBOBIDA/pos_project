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

type SettingService interface {
	GetSetting(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.Setting, *models.PaginationMetadata, error)
	AddSetting(ctx context.Context, input request.SettingRequestCreate) error
	UpdateSetting(ctx context.Context, id int, input request.SettingRequestUpdate) error
}

type settingservice struct {
	db *gorm.DB
}

func NewSettingService(db *gorm.DB) SettingService {
	return &settingservice{db: db}
}

func (s *settingservice) AddSetting(ctx context.Context, input request.SettingRequestCreate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		newdata := models.Setting{
			Key:               input.Key,
			Value:             input.Value,
			Group:             input.Group,
			ModelBaseBranchID: input.ModelBaseBranchID,
		}
		if err := tx.Create(&newdata).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

func (s *settingservice) UpdateSetting(ctx context.Context, id int, input request.SettingRequestUpdate) error {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	updates := map[string]interface{}{}
	if input.Key != nil {
		updates["key"] = input.Key
	}
	if input.Value != nil {
		updates["value"] = input.Value
	}
	if input.Group != nil {
		updates["group"] = input.Group
	}
	if input.ModelBaseBranchID != nil {
		updates["branch_id"] = input.ModelBaseBranchID.BranchID
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.Setting{}).Where("id =?", id).Updates(updates)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func (s *settingservice) GetSetting(ctx context.Context, pf request.Pagination, ft map[string]string, roleLevel int, branchID int) ([]response.Setting, *models.PaginationMetadata, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	var data []response.Setting
	var total int64
	offset := (pf.Page - 1) * pf.PageSize
	base := s.db.WithContext(ctx).
		Table("settings s").
		Joins("LEFT JOIN branches b ON b.id = s.branch_id")
	switch roleLevel {
	case models.LevelAdmin:
		if v := ft["branch_id"]; v != "" {
			base = base.Where("s.branch_id =?", v)
		}
	case models.LevelManager, models.LevelCashier:
		base = base.Where("s.branch_id =?", branchID)
	default:
		return nil, nil, errors.New("forbidden")
	}
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, nil, err
	}
	err := base.Session(&gorm.Session{}).
		Select("s.id AS id, s.`key` AS `key`, s.`value` AS `value`, s.`group` AS `group`, b.id AS branch_id, b.name AS branch_name").
		Order("s.branch_id DESC").
		Offset(offset).
		Limit(pf.PageSize).
		Scan(&data).Error
	if err != nil {
		return nil, nil, err
	}
	return data, utils.BuildPaginationMeta(pf, total), nil
}
