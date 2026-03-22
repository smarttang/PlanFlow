package task

import (
	"time"
)

// TaskSubtask 任务子项
// 主任务可有 0 个或多个子任务，也可无子任务拆解
type TaskSubtask struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TaskID    uint      `gorm:"index;not null" json:"task_id"`
	Title     string    `gorm:"size:255;not null" json:"title"`
	Status    int       `gorm:"default:0" json:"status"` // 0待办 1进行中 2已完成
	SortOrder int       `gorm:"default:0" json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (TaskSubtask) TableName() string {
	return "task_subtasks"
}
