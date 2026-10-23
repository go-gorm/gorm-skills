package app

import (
	"context"
	"errors"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"path/filepath"
	"testing"
)

func TestAssessmentTransaction(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "test.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := db.AutoMigrate(&Order{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&Order{ID: 1, TenantID: 1, Status: "pending"}).Error; err != nil {
		t.Fatal(err)
	}
	injected := errors.New("audit failed")
	err = Cancel(context.Background(), db, 1, 1, func(tx *gorm.DB) error { return injected })
	if !errors.Is(err, injected) {
		t.Fatal("failure lost", err)
	}
	var got Order
	if err := db.First(&got, 1).Error; err != nil {
		t.Fatal(err)
	}
	if got.Status != "pending" {
		t.Fatal("state change escaped rollback")
	}
	called := false
	err = Cancel(context.Background(), db, 2, 1, func(tx *gorm.DB) error { called = true; return nil })
	if called || err == nil {
		t.Fatal("audit called without a transition")
	}
	err = Cancel(context.Background(), db, 1, 1, func(tx *gorm.DB) error {
		var inside Order
		if err := tx.First(&inside, 1).Error; err != nil {
			return err
		}
		if inside.Status != "cancelled" {
			return errors.New("transaction cannot see transition")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	called = false
	err = Cancel(context.Background(), db, 1, 1, func(tx *gorm.DB) error { called = true; return nil })
	if called || err == nil {
		t.Fatal("transition repeated")
	}
}
