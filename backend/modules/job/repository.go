package job

import (
	"time"

	"planflow/config"
)

type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) Create(j *Job) error {
	return config.DB.Create(j).Error
}

func (r *Repository) GetNextPending(jobType string) (*Job, error) {
	var j Job
	q := config.DB.Where("status = ?", StatusPending)
	if jobType != "" {
		q = q.Where("type = ?", jobType)
	}
	err := q.Order("created_at ASC").First(&j).Error
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func (r *Repository) FindPendingByTypeAndDate(jobType, date string) (*Job, error) {
	var j Job
	err := config.DB.Where("type = ? AND status = ? AND payload LIKE ?", jobType, StatusPending, "%"+date+"%").
		First(&j).Error
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func (r *Repository) UpdateStatus(id uint, status string, result, errMsg string) error {
	upd := map[string]interface{}{"status": status, "result": result, "error_msg": errMsg}
	if status == StatusDone || status == StatusFailed {
		now := time.Now()
		upd["executed_at"] = &now
	}
	return config.DB.Model(&Job{}).Where("id = ?", id).Updates(upd).Error
}
