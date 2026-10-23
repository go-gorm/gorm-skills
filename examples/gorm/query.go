// Package examples demonstrates application-level query patterns, not a new ORM API.
package examples

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Order struct {
	ID       int64 `gorm:"primaryKey"`
	TenantID int64
	Status   string
	Enabled  bool
}

type OrderRow struct {
	ID     int64
	Status string
}

var ErrNotCancellable = errors.New("order not cancellable")

// ListOrders assumes tenantID was resolved by trusted authentication middleware.
// Ascending positive IDs define this example's cursor; it is not a snapshot.
func ListOrders(ctx context.Context, db *gorm.DB, tenantID, afterID int64, pageSize int) ([]OrderRow, error) {
	if tenantID <= 0 || afterID < 0 || pageSize < 1 || pageSize > 100 {
		return nil, errors.New("invalid list parameters")
	}
	rows := make([]OrderRow, 0)
	err := db.WithContext(ctx).Model(&Order{}).
		Select("id", "status").
		Where("tenant_id = ? AND id > ?", tenantID, afterID).
		Order("id ASC").Limit(pageSize).
		Find(&rows).Error
	return rows, err
}

// FindDisabled uses a value predicate so false is not omitted as a struct zero value.
func FindDisabled(ctx context.Context, db *gorm.DB, tenantID int64, status, requestedSort string) ([]OrderRow, error) {
	if tenantID <= 0 {
		return nil, errors.New("invalid tenant")
	}
	sorts := map[string]clause.OrderByColumn{
		"id_asc":  {Column: clause.Column{Name: "id"}},
		"id_desc": {Column: clause.Column{Name: "id"}, Desc: true},
	}
	order, ok := sorts[requestedSort]
	if !ok {
		return nil, errors.New("unsupported sort")
	}
	rows := make([]OrderRow, 0)
	err := db.WithContext(ctx).Model(&Order{}).Select("id", "status").
		Where("tenant_id = ? AND enabled = ? AND status = ?", tenantID, false, status).
		Order(order).Limit(100).Find(&rows).Error
	return rows, err
}

func CancelOrder(ctx context.Context, db *gorm.DB, tenantID, orderID int64) error {
	if tenantID <= 0 || orderID <= 0 {
		return ErrNotCancellable
	}
	result := db.WithContext(ctx).Model(&Order{}).
		Where("id = ? AND tenant_id = ? AND status = ?", orderID, tenantID, "pending").
		Update("status", "cancelled")
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return ErrNotCancellable
	}
	return nil
}

// CancelWithAudit rolls back the update if the database audit write fails.
// audit must use its tx argument; it must not perform external side effects.
func CancelWithAudit(ctx context.Context, db *gorm.DB, tenantID, orderID int64, audit func(*gorm.DB) error) error {
	if audit == nil {
		return errors.New("missing audit writer")
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := CancelOrder(ctx, tx, tenantID, orderID); err != nil {
			return err
		}
		return audit(tx)
	})
}
