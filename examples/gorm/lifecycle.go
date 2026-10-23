package examples

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Member demonstrates explicit default, null, serialization and deletion choices.
// The example unique email remains reserved even after soft deletion.
type Member struct {
	ID          int64  `gorm:"primaryKey"`
	TenantID    int64  `gorm:"uniqueIndex:member_tenant_email,priority:1;not null"`
	Email       string `gorm:"uniqueIndex:member_tenant_email,priority:2;not null"`
	Name        string
	Nickname    *string
	Enabled     *bool             `gorm:"default:true"`
	Preferences map[string]string `gorm:"serializer:json"`
	Roles       []Role            `gorm:"many2many:member_roles"`
	DeletedAt   gorm.DeletedAt    `gorm:"index"`
}

type Role struct {
	ID   int64 `gorm:"primaryKey"`
	Name string
}

func (m *Member) BeforeCreate(tx *gorm.DB) error {
	if m.TenantID <= 0 || strings.TrimSpace(m.Email) == "" {
		return errors.New("tenant and email are required")
	}
	return nil
}

type MemberPatch struct {
	Name    *string
	Enabled *bool
}

// PatchMember accepts only allowed fields. NULL clearing is deliberately not
// supported by this DTO, which distinguishes omission from a supplied Go zero.
func PatchMember(ctx context.Context, db *gorm.DB, tenantID, id int64, patch MemberPatch) error {
	if tenantID <= 0 || id <= 0 {
		return errors.New("invalid identity")
	}
	changes := map[string]any{}
	if patch.Name != nil {
		changes["name"] = *patch.Name
	}
	if patch.Enabled != nil {
		changes["enabled"] = *patch.Enabled
	}
	if len(changes) == 0 {
		return nil
	}
	return db.WithContext(ctx).Model(&Member{}).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Updates(changes).Error
}

// UpsertMemberName targets the declared unique key and does not overwrite
// preferences, enabled state, roles or the soft-delete marker on conflict.
// Existing soft-deleted members remain deleted. Callers must use trusted tenant
// identity and authorize this operation; this is not a public registration API.
func UpsertMemberName(ctx context.Context, db *gorm.DB, member *Member) error {
	return db.WithContext(ctx).Omit(clause.Associations).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "email"}},
			DoUpdates: clause.AssignmentColumns([]string{"name"}),
		}).Create(member).Error
}
