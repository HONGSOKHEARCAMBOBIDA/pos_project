package request

import "scaffold/internal/models"

type ShiftRequestCreate struct {
	OpenTime     string             `gorm:"column:open_time;not null;default:CURRENT_TIMESTAMP" json:"open_time"`
	CloseTime    *string            `gorm:"column:close_time" json:"close_time"`
	OpeningCash  float64            `gorm:"column:opening_cash;type:decimal(12,2);not null;default:0.00" json:"opening_cash"`
	ExpectedCash *float64           `gorm:"column:expected_cash;type:decimal(12,2)" json:"expected_cash"`
	ClosingCash  *float64           `gorm:"column:closing_cash;type:decimal(12,2)" json:"closing_cash"`
	Difference   *float64           `gorm:"column:difference;type:decimal(12,2)" json:"difference"`
	Status       models.StatusShift `gorm:"column:status;type:enum('open','closed');not null;default:open" json:"status"`
}
