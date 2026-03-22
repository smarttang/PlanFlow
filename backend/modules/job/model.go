package job

import (
	"time"
)

// JobType 任务类型
const (
	TypeDailyReminder  = "daily_reminder"
	TypeStatusReminder = "status_reminder"
	TypeDailySummary   = "daily_summary"
	TypeDailyReport    = "daily_report"
)

// JobStatus 任务状态
const (
	StatusPending = "pending"
	StatusRunning = "running"
	StatusDone    = "done"
	StatusFailed  = "failed"
)

type Job struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Type      string    `gorm:"size:50;index;not null" json:"type"`
	Payload   string    `gorm:"type:text" json:"payload"`
	Status    string    `gorm:"size:20;index;default:pending" json:"status"`
	Result    string    `gorm:"type:text" json:"result"`
	ErrorMsg  string    `gorm:"type:text" json:"error_msg"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	ExecutedAt *time.Time `json:"executed_at"`
}

func (Job) TableName() string {
	return "job_queue"
}
