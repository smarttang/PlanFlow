package completed

import (
	"planflow/config"
	"planflow/pkg/errors"

	"gorm.io/gorm"
)

func List(userID uint, page, pageSize int, date string) ([]CompletedTask, int64, error) {
	var list []CompletedTask
	var total int64
	db := config.DB.Model(&CompletedTask{}).Where("user_id = ?", userID)
	if date != "" {
		db = db.Where("DATE(completed_at) = ?", date)
	}
	db.Count(&total)
	err := db.Offset((page - 1) * pageSize).Limit(pageSize).Order("completed_at DESC").Find(&list).Error
	return list, total, errors.HandleDBError(err)
}

// ListByDateRange 按日期范围查询已完成任务（供日历视图使用）
func ListByDateRange(userID uint, startDate, endDate string) ([]CompletedTask, error) {
	var list []CompletedTask
	err := config.DB.Where("user_id = ? AND DATE(completed_at) BETWEEN ? AND ?", userID, startDate, endDate).
		Order("completed_at").Find(&list).Error
	return list, errors.HandleDBError(err)
}

// ListByDateForWorker 按日期查询所有用户的完成任务（供 Worker 日报使用）
func ListByDateForWorker(date string) ([]CompletedTask, error) {
	var list []CompletedTask
	err := config.DB.Where("DATE(completed_at) = ?", date).Order("user_id, completed_at").Find(&list).Error
	return list, errors.HandleDBError(err)
}

func GetByID(id, userID uint) (*CompletedTask, error) {
	var c CompletedTask
	err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&c).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrNotFound
		}
		return nil, errors.HandleDBError(err)
	}
	return &c, nil
}
