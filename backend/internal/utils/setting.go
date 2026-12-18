package utils

import (
	"scaffold/internal/models"

	"gorm.io/gorm"
)

func GetSetting(db *gorm.DB, key string) (string, error) {
	var setting models.Setting

	err := db.Where("`key` = ?", key).First(&setting).Error
	if err != nil {
		return "", err
	}

	if setting.Value == nil {
		return "", nil
	}

	return *setting.Value, nil
}
