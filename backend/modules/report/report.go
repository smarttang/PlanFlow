package report

import (
	"planflow/config"
	"planflow/modules/completed"
)

// ProjectHoursItem 项目工时统计项
type ProjectHoursItem struct {
	ProjectName string  `json:"project_name"`
	UserID      uint    `json:"user_id"`
	UserName    string  `json:"user_name"`
	TotalHours  float64 `json:"total_hours"`
	TaskCount   int64   `json:"task_count"`
}

// ProjectHours 按项目统计工时，userID=0 表示管理员查全部
func ProjectHours(userID uint, startDate, endDate string) ([]ProjectHoursItem, error) {
	var results []struct {
		ProjectName string
		UserID      uint
		TotalHours  float64
		TaskCount   int64
	}
	db := config.DB.Model(&completed.CompletedTask{}).
		Select("COALESCE(NULLIF(TRIM(project_name), ''), '(未归类)') as project_name, user_id, COALESCE(SUM(hours), 0) as total_hours, COUNT(*) as task_count").
		Group("COALESCE(NULLIF(TRIM(project_name), ''), '(未归类)'), user_id")
	if userID > 0 {
		db = db.Where("user_id = ?", userID)
	}
	if startDate != "" {
		db = db.Where("DATE(completed_at) >= ?", startDate)
	}
	if endDate != "" {
		db = db.Where("DATE(completed_at) <= ?", endDate)
	}
	if err := db.Scan(&results).Error; err != nil {
		return nil, err
	}
	items := make([]ProjectHoursItem, len(results))
	for i, r := range results {
		items[i] = ProjectHoursItem{
			ProjectName: r.ProjectName,
			UserID:      r.UserID,
			TotalHours:  r.TotalHours,
			TaskCount:   r.TaskCount,
		}
	}
	return items, nil
}
