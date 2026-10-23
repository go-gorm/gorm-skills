package app

import (
	"context"
	"gorm.io/gorm"
)

type User struct {
	ID       int64 `gorm:"primaryKey"`
	TenantID int64
	Name     string
	Enabled  bool
}

type Patch struct {
	Name    *string
	Enabled *bool
}

// tenantID is supplied by authenticated middleware. Missing rows are a no-op.
func UpdateUser(ctx context.Context, db *gorm.DB, tenantID, id int64, in Patch) error {
	changes := User{}
	if in.Name != nil {
		changes.Name = *in.Name
	}
	if in.Enabled != nil {
		changes.Enabled = *in.Enabled
	}
	return db.WithContext(ctx).Model(&User{}).Where("id = ?", id).Updates(changes).Error
}
