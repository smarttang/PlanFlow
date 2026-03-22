package permission

import (
	"time"
)

type Permission struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	ParentID    *uint      `gorm:"index" json:"parent_id"`
	Code        string     `gorm:"size:100;uniqueIndex" json:"code"`
	Name        string     `gorm:"size:100" json:"name"`
	Type        string     `gorm:"size:20;default:function" json:"type"` // menu | function | data
	SortOrder   int        `gorm:"default:0" json:"sort_order"`
	Disabled    bool       `gorm:"default:false" json:"disabled"`
	Description string     `gorm:"size:255" json:"description"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (Permission) TableName() string {
	return "permissions"
}
