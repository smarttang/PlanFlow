package task

import (
	"time"
)

// OverdueAction 延期后续动作
const (
	OverdueActionPutBack = "put_back" // 放回期望池
	OverdueActionAbandon = "abandon"  // 放弃
)

type TaskOverdueLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TaskID    uint      `gorm:"index;not null" json:"task_id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	Review    string    `gorm:"type:text" json:"review"`
	Action    string    `gorm:"size:20;not null" json:"action"`
	CreatedAt time.Time `json:"created_at"`
}

func (TaskOverdueLog) TableName() string {
	return "task_overdue_logs"
}
