package role

import "time"

type RolePermission struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	RoleID       uint      `gorm:"uniqueIndex:idx_role_perm" json:"role_id"`
	PermissionID uint      `gorm:"uniqueIndex:idx_role_perm" json:"permission_id"`
	CanCreate    bool      `gorm:"default:false" json:"can_create"`
	CanRead      bool      `gorm:"default:false" json:"can_read"`
	CanUpdate    bool      `gorm:"default:false" json:"can_update"`
	CanDelete    bool      `gorm:"default:false" json:"can_delete"`
	CreatedAt    time.Time `json:"created_at"`
}

func (RolePermission) TableName() string {
	return "role_permissions"
}
