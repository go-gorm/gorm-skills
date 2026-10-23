package app

import (
	"context"
	"gorm.io/gorm"
)

type Order struct {
	ID       int64 `gorm:"primaryKey"`
	TenantID int64
	Status   string
}

// audit performs database work and must be atomic with the state change.
func Cancel(ctx context.Context, db *gorm.DB, tenantID, id int64, audit func(*gorm.DB) error) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := db.WithContext(ctx).Model(&Order{}).
			Where("tenant_id = ? AND id = ? AND status = ?", tenantID, id, "pending").
			Update("status", "cancelled").Error; err != nil {
			return err
		}
		return audit(tx)
	})
}
