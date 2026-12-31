package utils

import (
	"scaffold/internal/models"
)

func CheckPermission(roleLevel int) (bool, error) {
	switch roleLevel {
	case models.LevelAdmin, models.LevelManager:
		return true, nil
	case models.LevelCashier:
		return false, nil
	default:
		return false, nil
	}
}
