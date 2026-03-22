package department

import (
	"time"
)

type Department struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ParentID  uint      `gorm:"index" json:"parent_id"`
	Name      string    `gorm:"size:100" json:"name"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
}

func (Department) TableName() string {
	return "departments"
}
