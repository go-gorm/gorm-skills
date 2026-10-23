package examples

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func fixture(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "test.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&Order{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]Order{
		{ID: 1, TenantID: 1, Status: "pending", Enabled: false},
		{ID: 2, TenantID: 2, Status: "pending", Enabled: false},
		{ID: 3, TenantID: 1, Status: "pending", Enabled: true},
		{ID: 4, TenantID: 1, Status: "pending", Enabled: false},
		{ID: 5, TenantID: 1, Status: "x' OR 1=1 --", Enabled: false},
	}).Error; err != nil {
		t.Fatal(err)
	}
	return db
}

func ids(rows []OrderRow) []int64 {
	out := make([]int64, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.ID)
	}
	return out
}

func TestScopedPagination(t *testing.T) {
	db := fixture(t)
	ctx := context.Background()
	var got []int64
	var cursor int64
	for {
		rows, err := ListOrders(ctx, db, 1, cursor, 2)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) == 0 {
			break
		}
		got = append(got, ids(rows)...)
		cursor = rows[len(rows)-1].ID
		if len(got) > 10 {
			t.Fatal("pagination did not terminate")
		}
	}
	if !reflect.DeepEqual(got, []int64{1, 3, 4, 5}) {
		t.Fatal(got)
	}
	for _, limit := range []int{-1, 0, 101} {
		if _, err := ListOrders(ctx, db, 1, 0, limit); err == nil {
			t.Fatalf("accepted limit %d", limit)
		}
	}
}

func TestZeroValueBindingAndSorting(t *testing.T) {
	db := fixture(t)
	ctx := context.Background()
	rows, err := FindDisabled(ctx, db, 1, "pending", "id_desc")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ids(rows), []int64{4, 1}) {
		t.Fatal(rows)
	}
	rows, err = FindDisabled(ctx, db, 1, "x' OR 1=1 --", "id_asc")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ids(rows), []int64{5}) {
		t.Fatal(rows)
	}
	if _, err := FindDisabled(ctx, db, 1, "pending", "id; DROP TABLE orders"); err == nil {
		t.Fatal("accepted sort fragment")
	}
	rows, err = FindDisabled(ctx, db, 3, "pending", "id_asc")
	if err != nil || len(rows) != 0 {
		t.Fatalf("empty result: %v %v", rows, err)
	}
}

func TestConditionalUpdate(t *testing.T) {
	db := fixture(t)
	ctx := context.Background()
	if err := CancelOrder(ctx, db, 2, 1); !errors.Is(err, ErrNotCancellable) {
		t.Fatal(err)
	}
	if err := CancelOrder(ctx, db, 1, 1); err != nil {
		t.Fatal(err)
	}
	if err := CancelOrder(ctx, db, 1, 1); !errors.Is(err, ErrNotCancellable) {
		t.Fatal(err)
	}
	var order Order
	if err := db.First(&order, 2).Error; err != nil {
		t.Fatal(err)
	}
	if order.Status != "pending" {
		t.Fatal("modified another tenant")
	}
}

func TestTransactionRollback(t *testing.T) {
	db := fixture(t)
	injected := errors.New("audit failed")
	err := CancelWithAudit(context.Background(), db, 1, 1, func(tx *gorm.DB) error {
		var order Order
		if err := tx.First(&order, 1).Error; err != nil {
			return err
		}
		if order.Status != "cancelled" {
			t.Fatal("transaction did not see its update")
		}
		return injected
	})
	if !errors.Is(err, injected) {
		t.Fatal(err)
	}
	var order Order
	if err := db.First(&order, 1).Error; err != nil {
		t.Fatal(err)
	}
	if order.Status != "pending" {
		t.Fatal("update did not roll back")
	}
}
