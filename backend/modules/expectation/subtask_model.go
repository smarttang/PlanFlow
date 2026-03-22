package expectation

import (
	"time"
)

// ExpectationSubtask 期望子项
type ExpectationSubtask struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	ExpectationID uint      `gorm:"index;not null" json:"expectation_id"`
	Title         string    `gorm:"size:255;not null" json:"title"`
	SortOrder     int       `gorm:"default:0" json:"sort_order"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (ExpectationSubtask) TableName() string {
	return "expectation_subtasks"
}
