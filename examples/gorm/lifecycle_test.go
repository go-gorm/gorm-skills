package examples

import (
	"context"
	"errors"
	"testing"

	"gorm.io/gorm"
)

func memberFixture(t *testing.T) *gorm.DB {
	t.Helper()
	db := fixture(t)
	if err := db.AutoMigrate(&Member{}, &Role{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestCreateDefaultsNullAndSerializer(t *testing.T) {
	db := memberFixture(t)
	disabled := false
	members := []Member{
		{TenantID: 1, Email: "one@example.test", Enabled: &disabled, Preferences: map[string]string{"theme": "dark"}},
		{TenantID: 1, Email: "two@example.test"},
	}
	if err := db.Create(&members).Error; err != nil {
		t.Fatal(err)
	}
	var stored []Member
	if err := db.Order("id ASC").Find(&stored).Error; err != nil {
		t.Fatal(err)
	}
	if len(stored) != 2 || stored[0].ID == 0 {
		t.Fatal(stored)
	}
	if stored[0].Enabled == nil || *stored[0].Enabled {
		t.Fatal("explicit false lost")
	}
	if stored[1].Enabled == nil || !*stored[1].Enabled {
		t.Fatal("default not applied")
	}
	if stored[0].Nickname != nil {
		t.Fatal("NULL nickname lost")
	}
	if stored[0].Preferences["theme"] != "dark" {
		t.Fatal("serializer round trip failed")
	}
}

func TestPatchAndUniqueConstraint(t *testing.T) {
	db := memberFixture(t)
	member := Member{TenantID: 1, Email: "one@example.test", Name: "Original"}
	if err := db.Create(&member).Error; err != nil {
		t.Fatal(err)
	}
	disabled := false
	if err := PatchMember(context.Background(), db, 1, member.ID, MemberPatch{Enabled: &disabled}); err != nil {
		t.Fatal(err)
	}
	var got Member
	if err := db.First(&got, member.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.Name != "Original" || got.Enabled == nil || *got.Enabled {
		t.Fatal(got)
	}
	otherName := "Wrong tenant"
	if err := PatchMember(context.Background(), db, 2, member.ID, MemberPatch{Name: &otherName}); err != nil {
		t.Fatal(err)
	}
	var unchanged Member
	if err := db.First(&unchanged, member.ID).Error; err != nil {
		t.Fatal(err)
	}
	if unchanged.Name != "Original" {
		t.Fatal("cross-tenant patch")
	}
	if err := db.Create(&Member{TenantID: 1, Email: member.Email}).Error; err == nil {
		t.Fatal("duplicate accepted")
	}
	if err := db.Create(&Member{TenantID: 2, Email: member.Email}).Error; err != nil {
		t.Fatal("tenant-local unique key", err)
	}
}

func TestUpsertUpdatesOnlyName(t *testing.T) {
	db := memberFixture(t)
	disabled := false
	member := Member{TenantID: 1, Email: "one@example.test", Name: "Before", Enabled: &disabled, Preferences: map[string]string{"theme": "dark"}}
	if err := db.Create(&member).Error; err != nil {
		t.Fatal(err)
	}
	replacement := Member{TenantID: 1, Email: member.Email, Name: "After", Preferences: map[string]string{"theme": "light"}}
	if err := UpsertMemberName(context.Background(), db, &replacement); err != nil {
		t.Fatal(err)
	}
	var got Member
	if err := db.First(&got, member.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.Name != "After" || got.Enabled == nil || *got.Enabled || got.Preferences["theme"] != "dark" {
		t.Fatal(got)
	}
	var count int64
	if err := db.Model(&Member{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatal("upsert created a duplicate")
	}
}

func TestSoftDeleteAndRestore(t *testing.T) {
	db := memberFixture(t)
	member := Member{TenantID: 1, Email: "one@example.test"}
	if err := db.Create(&member).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Where("tenant_id = ?", 1).Delete(&member).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.First(&Member{}, member.ID).Error; !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatal(err)
	}
	var deleted Member
	if err := db.Unscoped().First(&deleted, member.ID).Error; err != nil {
		t.Fatal(err)
	}
	if !deleted.DeletedAt.Valid {
		t.Fatal("missing delete marker")
	}
	result := db.Unscoped().Model(&Member{}).Where("id = ? AND tenant_id = ?", member.ID, 1).Update("deleted_at", nil)
	if result.Error != nil || result.RowsAffected != 1 {
		t.Fatal(result.Error, result.RowsAffected)
	}
	if err := db.First(&Member{}, member.ID).Error; err != nil {
		t.Fatal("restore failed", err)
	}
}

func TestAssociationClearPreservesTargets(t *testing.T) {
	db := memberFixture(t)
	member := Member{TenantID: 1, Email: "one@example.test", Roles: []Role{{Name: "reader"}, {Name: "writer"}}}
	if err := db.Create(&member).Error; err != nil {
		t.Fatal(err)
	}
	var loaded Member
	if err := db.Preload("Roles").First(&loaded, member.ID).Error; err != nil {
		t.Fatal(err)
	}
	if len(loaded.Roles) != 2 {
		t.Fatal(loaded.Roles)
	}
	if err := db.Model(&member).Association("Roles").Clear(); err != nil {
		t.Fatal(err)
	}
	var after Member
	if err := db.Preload("Roles").First(&after, member.ID).Error; err != nil {
		t.Fatal(err)
	}
	if len(after.Roles) != 0 {
		t.Fatal("links remain")
	}
	var count int64
	if err := db.Model(&Role{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatal("clearing links deleted roles")
	}
}

func TestHookAndGenericsContext(t *testing.T) {
	db := memberFixture(t)
	ctx := context.Background()
	invalid := Member{TenantID: 1}
	if err := gorm.G[Member](db).Create(ctx, &invalid); err == nil {
		t.Fatal("invalid member accepted")
	}
	var count int64
	if err := db.Model(&Member{}).Count(&count).Error; err != nil || count != 0 {
		t.Fatal(err, count)
	}
	member := Member{TenantID: 1, Email: "one@example.test"}
	if err := gorm.G[Member](db).Create(ctx, &member); err != nil {
		t.Fatal(err)
	}
	got, err := gorm.G[Member](db).Where("id = ? AND tenant_id = ?", member.ID, 1).First(ctx)
	if err != nil || got.ID != member.ID {
		t.Fatal(err, got)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	_, err = gorm.G[Member](db).First(cancelled)
	if !errors.Is(err, context.Canceled) {
		t.Fatal("context not propagated", err)
	}
}
