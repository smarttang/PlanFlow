package daily_report

import (
	"planflow/config"
	"planflow/pkg/errors"

	"gorm.io/gorm"
)

// ListTemplates 获取所有模板（按 sort_order 排序）
func ListTemplates() ([]DailyReportTemplate, error) {
	var list []DailyReportTemplate
	err := config.DB.Order("sort_order ASC, id ASC").Find(&list).Error
	return list, errors.HandleDBError(err)
}

// CreateReport 创建日报记录
func CreateReport(userID uint, reportDate, content string) (*DailyReport, error) {
	r := &DailyReport{
		UserID:     userID,
		ReportDate: reportDate,
		Content:    content,
	}
	err := config.DB.Create(r).Error
	return r, errors.HandleDBError(err)
}

// UpdateReport 更新日报内容
func UpdateReport(id uint, content string) (*DailyReport, error) {
	var r DailyReport
	if err := config.DB.First(&r, id).Error; err != nil {
		return nil, errors.HandleDBError(err)
	}
	r.Content = content
	if err := config.DB.Save(&r).Error; err != nil {
		return nil, errors.HandleDBError(err)
	}
	return &r, nil
}

// GetReportByUserAndDate 获取用户某日日报（用于去重）
func GetReportByUserAndDate(userID uint, reportDate string) (*DailyReport, error) {
	var r DailyReport
	err := config.DB.Where("user_id = ? AND report_date = ?", userID, reportDate).First(&r).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, errors.HandleDBError(err)
	}
	return &r, nil
}
