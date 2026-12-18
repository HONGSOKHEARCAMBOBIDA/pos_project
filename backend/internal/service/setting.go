package service

import "context"

type SettingService interface {
	GetSetting(ctx context.Context)
}
