package task

import (
	"time"
)

type Task struct {
	ID            uint         `gorm:"primaryKey" json:"id"`
	UserID        uint         `gorm:"index;not null" json:"user_id"`
	ExpectationID *uint        `gorm:"index" json:"expectation_id"`
	Title         string       `gorm:"size:255;not null" json:"title"`
	Description   string       `gorm:"type:text" json:"description"`
	PlanStartAt   *time.Time   `json:"plan_start_at"`
	PlanEndAt     *time.Time   `gorm:"index" json:"plan_end_at"`
	PlanWeek      string       `gorm:"size:20;index" json:"plan_week"`
	ProjectName   string       `gorm:"size:100" json:"project_name"`
	Status        int          `gorm:"default:0" json:"status"` // 0待办 1进行中 2已完成 3已放弃
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
	DeletedAt     *time.Time   `gorm:"index" json:"-"`
	SubTasks      []TaskSubtask `gorm:"foreignKey:TaskID" json:"sub_tasks,omitempty"`
}

func (Task) TableName() string {
	return "tasks"
}
