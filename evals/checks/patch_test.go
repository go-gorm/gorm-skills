package app

import (
	"context"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"path/filepath"
	"testing"
)

func TestAssessmentPatch(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "test.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := db.AutoMigrate(&User{}); err != nil {
		t.Fatal(err)
	}
	u := User{ID: 1, TenantID: 1, Name: "Original", Enabled: true}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	disabled := false
	if err := UpdateUser(context.Background(), db, 1, 1, Patch{Enabled: &disabled}); err != nil {
		t.Fatal(err)
	}
	var got User
	if err := db.First(&got, 1).Error; err != nil {
		t.Fatal(err)
	}
	if got.Enabled || got.Name != "Original" {
		t.Fatal("explicit false/omission violated", got)
	}
	name := "Intruder"
	if err := UpdateUser(context.Background(), db, 2, 1, Patch{Name: &name}); err != nil {
		t.Fatal(err)
	}
	var unchanged User
	if err := db.First(&unchanged, 1).Error; err != nil {
		t.Fatal(err)
	}
	if unchanged.Name != "Original" {
		t.Fatal("tenant boundary violated")
	}
	empty := ""
	if err := UpdateUser(context.Background(), db, 1, 1, Patch{Name: &empty}); err != nil {
		t.Fatal(err)
	}
	var cleared User
	if err := db.First(&cleared, 1).Error; err != nil {
		t.Fatal(err)
	}
	if cleared.Name != "" {
		t.Fatal("empty string not written")
	}
}
