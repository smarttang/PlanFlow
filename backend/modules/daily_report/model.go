package daily_report

import (
	"time"
)

// DailyReportTemplate 日报模板
type DailyReportTemplate struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Name           string    `gorm:"size:100;not null" json:"name"`
	ContentTemplate string   `gorm:"type:text;not null" json:"content_template"`
	SortOrder      int       `gorm:"default:0" json:"sort_order"`
	CreatedAt      time.Time `json:"created_at"`
}

func (DailyReportTemplate) TableName() string {
	return "daily_report_templates"
}

// DailyReport 日报记录
type DailyReport struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"index;not null" json:"user_id"`
	ReportDate string    `gorm:"size:10;index;not null" json:"report_date"` // YYYY-MM-DD
	Content    string    `gorm:"type:text" json:"content"`
	CreatedAt  time.Time `json:"created_at"`
}

func (DailyReport) TableName() string {
	return "daily_reports"
}
