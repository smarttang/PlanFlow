package menu

import (
	"time"
)

type Menu struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ParentID  uint      `gorm:"index" json:"parent_id"`
	Path      string    `gorm:"size:255" json:"path"`
	Name      string    `gorm:"size:100" json:"name"`
	Icon      string    `gorm:"size:100" json:"icon"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
}

func (Menu) TableName() string {
	return "menus"
}
