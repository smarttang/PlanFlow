package task

import (
	"planflow/config"
	"planflow/pkg/errors"

	"gorm.io/gorm"
)

// SubtaskCreateDTO 创建子任务
type SubtaskCreateDTO struct {
	Title string `json:"title"`
}

// SubtaskUpdateDTO 更新子任务
type SubtaskUpdateDTO struct {
	Title  string `json:"title"`
	Status *int   `json:"status"` // 可选，nil 表示不更新
}

// ListSubtaskByTaskID 获取任务下的子任务
func ListSubtaskByTaskID(taskID, userID uint) ([]TaskSubtask, error) {
	if _, err := GetByID(taskID, userID); err != nil {
		return nil, err
	}
	var list []TaskSubtask
	err := config.DB.Where("task_id = ?", taskID).Order("sort_order, id").Find(&list).Error
	return list, errors.HandleDBError(err)
}

// CreateSubtask 创建子任务
func CreateSubtask(taskID, userID uint, dto *SubtaskCreateDTO) (*TaskSubtask, error) {
	if _, err := GetByID(taskID, userID); err != nil {
		return nil, err
	}
	var maxOrder int
	config.DB.Model(&TaskSubtask{}).Where("task_id = ?", taskID).Select("COALESCE(MAX(sort_order), 0)").Scan(&maxOrder)
	st := &TaskSubtask{
		TaskID:    taskID,
		Title:     dto.Title,
		Status:    0,
		SortOrder: maxOrder + 1,
	}
	err := config.DB.Create(st).Error
	return st, errors.HandleDBError(err)
}

// UpdateSubtask 更新子任务
func UpdateSubtask(subtaskID, taskID, userID uint, dto *SubtaskUpdateDTO) (*TaskSubtask, error) {
	if _, err := GetByID(taskID, userID); err != nil {
		return nil, err
	}
	var st TaskSubtask
	if err := config.DB.Where("id = ? AND task_id = ?", subtaskID, taskID).First(&st).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrNotFound
		}
		return nil, errors.HandleDBError(err)
	}
	if dto.Title != "" {
		st.Title = dto.Title
	}
	if dto.Status != nil {
		st.Status = *dto.Status
	}
	err := config.DB.Save(&st).Error
	return &st, errors.HandleDBError(err)
}

// DeleteSubtask 删除子任务
func DeleteSubtask(subtaskID, taskID, userID uint) error {
	if _, err := GetByID(taskID, userID); err != nil {
		return err
	}
	result := config.DB.Where("id = ? AND task_id = ?", subtaskID, taskID).Delete(&TaskSubtask{})
	if result.Error != nil {
		return errors.HandleDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errors.ErrNotFound
	}
	return nil
}
