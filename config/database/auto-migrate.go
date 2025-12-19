package database

import (
	"fmt"
	"transfer-money-api/features/domain"

	"gorm.io/gorm"
)

func AutoMigrate(DB *gorm.DB) error {
	if err := DB.AutoMigrate(&domain.User{}, &domain.RefreshToken{}, &domain.TopUp{}, &domain.Payment{}, &domain.Transfer{}); err != nil {
		return fmt.Errorf("failed to auto migrate models: %w", err)
	}

	return nil
}
