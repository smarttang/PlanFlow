package completed

import (
	"time"
)

type CompletedTask struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"index;not null" json:"user_id"`
	TaskID       uint      `gorm:"index" json:"task_id"`
	Title        string    `gorm:"size:255" json:"title"`
	Description  string    `gorm:"type:text" json:"description"`
	ProjectName  string    `gorm:"size:100;index" json:"project_name"`
	Hours        float64   `gorm:"type:decimal(10,2);default:1" json:"hours"`
	CompletedAt  time.Time `gorm:"index" json:"completed_at"`
	CreatedAt    time.Time `json:"created_at"`
}

func (CompletedTask) TableName() string {
	return "completed_tasks"
}
