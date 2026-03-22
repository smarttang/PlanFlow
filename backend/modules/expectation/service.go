package expectation

import (
	"planflow/config"
	"planflow/pkg/errors"
	"strings"

	"gorm.io/gorm"
)

func List(userID uint, page, pageSize int) ([]Expectation, int64, error) {
	var list []Expectation
	var total int64
	db := config.DB.Model(&Expectation{}).Where("user_id = ?", userID)
	db.Count(&total)
	err := db.Preload("SubTasks").Offset((page - 1) * pageSize).Limit(pageSize).Order("id DESC").Find(&list).Error
	return list, total, errors.HandleDBError(err)
}

func Create(userID uint, dto *CreateDTO) (*Expectation, error) {
	e := &Expectation{
		UserID:      userID,
		Title:       dto.Title,
		Description: dto.Description,
		Priority:    dto.Priority,
		ProjectName: dto.ProjectName,
		ParentID:    dto.ParentID,
		Status:      0,
	}
	if err := config.DB.Create(e).Error; err != nil {
		return nil, errors.HandleDBError(err)
	}
	if dto.HasSubTasks && len(dto.SubTaskTitles) > 0 {
		for i, t := range dto.SubTaskTitles {
			if t = strings.TrimSpace(t); t != "" {
				config.DB.Create(&ExpectationSubtask{ExpectationID: e.ID, Title: t, SortOrder: i})
			}
		}
	}
	return e, nil
}

func GetByID(id, userID uint) (*Expectation, error) {
	var e Expectation
	err := config.DB.Preload("SubTasks").Where("id = ? AND user_id = ?", id, userID).First(&e).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrNotFound
		}
		return nil, errors.HandleDBError(err)
	}
	return &e, nil
}

func Update(id, userID uint, dto *UpdateDTO) (*Expectation, error) {
	e, err := GetByID(id, userID)
	if err != nil {
		return nil, err
	}
	if dto.Title != "" {
		e.Title = dto.Title
	}
	if dto.Description != "" {
		e.Description = dto.Description
	}
	e.Priority = dto.Priority
	e.ProjectName = dto.ProjectName
	e.Status = dto.Status
	if err := config.DB.Save(e).Error; err != nil {
		return nil, errors.HandleDBError(err)
	}
	// 更新子任务：先删除旧的，再创建新的
	config.DB.Where("expectation_id = ?", id).Delete(&ExpectationSubtask{})
	if dto.HasSubTasks && len(dto.SubTaskTitles) > 0 {
		for i, t := range dto.SubTaskTitles {
			if t = strings.TrimSpace(t); t != "" {
				config.DB.Create(&ExpectationSubtask{ExpectationID: id, Title: t, SortOrder: i})
			}
		}
	}
	return GetByID(id, userID)
}

func Delete(id, userID uint) error {
	// 先删子任务
	config.DB.Where("expectation_id = ?", id).Delete(&ExpectationSubtask{})
	result := config.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&Expectation{})
	if result.Error != nil {
		return errors.HandleDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errors.ErrNotFound
	}
	return nil
}
