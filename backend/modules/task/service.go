package task

import (
	"planflow/config"
	"planflow/modules/completed"
	"planflow/modules/expectation"
	"planflow/pkg/errors"
	"time"

	"gorm.io/gorm"
)

// ListByDateRange 按日期范围查询任务（供日历视图使用）
func ListByDateRange(userID uint, startDate, endDate string) ([]Task, error) {
	var list []Task
	err := config.DB.Where("user_id = ? AND status NOT IN (2, 3)", userID).
		Where("(plan_start_at IS NOT NULL AND DATE(plan_start_at) BETWEEN ? AND ?) OR (plan_end_at IS NOT NULL AND DATE(plan_end_at) BETWEEN ? AND ?)",
			startDate, endDate, startDate, endDate).
		Order("plan_start_at").Find(&list).Error
	return list, errors.HandleDBError(err)
}

// ListByDateForWorker 获取某日计划的任务（供 Worker 每日提醒使用）
func ListByDateForWorker(date string) ([]Task, error) {
	var list []Task
	// 计划开始或结束在该日期的未完成任务（排除已完成）
	err := config.DB.Where("status != 2 AND ((plan_start_at IS NOT NULL AND DATE(plan_start_at) = ?) OR (plan_end_at IS NOT NULL AND DATE(plan_end_at) = ?))", date, date).Order("user_id, plan_start_at").Find(&list).Error
	return list, errors.HandleDBError(err)
}

// ListStaleForWorker 获取多日未更新且未完成的任务（供 Worker 状态提醒使用）
// days: 未更新天数阈值，如 3 表示 updated_at 早于 3 天前
func ListStaleForWorker(days int) ([]Task, error) {
	if days < 1 {
		days = 3
	}
	threshold := time.Now().AddDate(0, 0, -days)
	var list []Task
	// status: 0待办 1进行中 2已完成 3已放弃，排除已完成和已放弃
	err := config.DB.Where("status NOT IN (2, 3) AND updated_at < ?", threshold).
		Order("user_id, updated_at").Find(&list).Error
	return list, errors.HandleDBError(err)
}

func List(userID uint, page, pageSize int, planWeek string) ([]Task, int64, error) {
	var list []Task
	var total int64
	db := config.DB.Model(&Task{}).Where("user_id = ?", userID)
	if planWeek != "" {
		db = db.Where("plan_week = ?", planWeek)
	}
	db.Count(&total)
	err := db.Preload("SubTasks").Offset((page - 1) * pageSize).Limit(pageSize).Order("id DESC").Find(&list).Error
	return list, total, errors.HandleDBError(err)
}

func Create(userID uint, dto *CreateDTO) (*Task, error) {
	t := &Task{
		UserID:       userID,
		ExpectationID: dto.ExpectationID,
		Title:        dto.Title,
		Description:  dto.Description,
		PlanStartAt:  dto.PlanStartAt,
		PlanEndAt:    dto.PlanEndAt,
		PlanWeek:     dto.PlanWeek,
		ProjectName:  dto.ProjectName,
		Status:       0,
	}
	if err := config.DB.Create(t).Error; err != nil {
		return nil, errors.HandleDBError(err)
	}
	// 从期望复制子任务
	if dto.ExpectationID != nil {
		var expSubs []expectation.ExpectationSubtask
		config.DB.Where("expectation_id = ?", *dto.ExpectationID).Order("sort_order, id").Find(&expSubs)
		for i, s := range expSubs {
			config.DB.Create(&TaskSubtask{TaskID: t.ID, Title: s.Title, Status: 0, SortOrder: i})
		}
	}
	return t, nil
}

func GetByID(id, userID uint) (*Task, error) {
	var t Task
	err := config.DB.Preload("SubTasks").Where("id = ? AND user_id = ?", id, userID).First(&t).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrNotFound
		}
		return nil, errors.HandleDBError(err)
	}
	return &t, nil
}

func Update(id, userID uint, dto *UpdateDTO) (*Task, error) {
	t, err := GetByID(id, userID)
	if err != nil {
		return nil, err
	}
	if dto.Title != "" {
		t.Title = dto.Title
	}
	t.Description = dto.Description
	t.PlanStartAt = dto.PlanStartAt
	t.PlanEndAt = dto.PlanEndAt
	t.PlanWeek = dto.PlanWeek
	t.ProjectName = dto.ProjectName
	if dto.Status >= 0 {
		t.Status = dto.Status
	}
	err = config.DB.Save(t).Error
	return t, errors.HandleDBError(err)
}

func Delete(id, userID uint) error {
	// 先删子任务，避免 FK 或软删除顺序问题
	config.DB.Where("task_id = ?", id).Delete(&TaskSubtask{})
	result := config.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&Task{})
	if result.Error != nil {
		return errors.HandleDBError(result.Error)
	}
	if result.RowsAffected == 0 {
		return errors.ErrNotFound
	}
	return nil
}

// OverdueReviewDTO 延期复盘请求
type OverdueReviewDTO struct {
	Review string `json:"review"`
	Action string `json:"action"` // put_back | abandon
}

// SubmitOverdueReview 提交延期复盘：放回期望池或放弃
func SubmitOverdueReview(id, userID uint, dto *OverdueReviewDTO) error {
	t, err := GetByID(id, userID)
	if err != nil {
		return err
	}
	if dto.Action != OverdueActionPutBack && dto.Action != OverdueActionAbandon {
		return errors.NewBizError(errors.CodeInvalidParams, "action 必须为 put_back 或 abandon")
	}
	now := time.Now()
	log := &TaskOverdueLog{
		TaskID: id, UserID: userID, Review: dto.Review, Action: dto.Action, CreatedAt: now,
	}
	if err := config.DB.Create(log).Error; err != nil {
		return errors.HandleDBError(err)
	}
	if dto.Action == OverdueActionPutBack {
		exp := &expectation.Expectation{
			UserID: userID, Title: t.Title, Description: t.Description, ProjectName: t.ProjectName, Status: 0,
		}
		if err := config.DB.Create(exp).Error; err != nil {
			return errors.HandleDBError(err)
		}
		return config.DB.Delete(t).Error
	}
	// abandon: 更新状态为已放弃
	return config.DB.Model(t).Update("status", 3).Error
}

func Complete(id, userID uint) error {
	t, err := GetByID(id, userID)
	if err != nil {
		return err
	}
	// 删除子任务（主任务完成时子任务不再保留）
	config.DB.Where("task_id = ?", id).Delete(&TaskSubtask{})
	now := time.Now()
	hours := 1.0
	if t.PlanStartAt != nil && t.PlanEndAt != nil && t.PlanEndAt.After(*t.PlanStartAt) {
		hours = t.PlanEndAt.Sub(*t.PlanStartAt).Hours()
		if hours < 0.25 {
			hours = 0.25
		}
	}
	ct := &completed.CompletedTask{
		UserID:      userID,
		TaskID:      t.ID,
		Title:       t.Title,
		Description: t.Description,
		ProjectName: t.ProjectName,
		Hours:       hours,
		CompletedAt: now,
	}
	if err := config.DB.Create(ct).Error; err != nil {
		return errors.HandleDBError(err)
	}
	return config.DB.Delete(t).Error
}
