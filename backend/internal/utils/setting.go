package utils

import (
	"context"
	"errors"
	"scaffold/internal/models"

	"gorm.io/gorm"
)

func GetSettingValue(ctx context.Context, db *gorm.DB, key string, branchID int) (string, error) {
	var setting models.Setting

	err := db.WithContext(ctx).
		Table("settings s").
		Select("s.*").
		Where("s.key = ? AND s.branch_id = ?", key, branchID).
		First(&setting).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}
	if setting.Value == nil {
		return "", nil
	}
	return *setting.Value, nil
}
