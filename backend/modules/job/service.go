package job

import (
	"encoding/json"
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// ClaimOrCreate 领取或创建任务。若今日该类型无待处理任务则创建，返回待处理任务
func (s *Service) ClaimOrCreate(jobType string) (*Job, error) {
	date := time.Now().Format("2006-01-02")
	payload, _ := json.Marshal(map[string]string{"date": date})

	// 查找今日是否已有待处理
	j, err := s.repo.FindPendingByTypeAndDate(jobType, date)
	if err == nil && j != nil {
		return j, nil
	}

	// 创建新任务
	j = &Job{
		Type:    jobType,
		Payload: string(payload),
		Status:  StatusPending,
	}
	if err := s.repo.Create(j); err != nil {
		return nil, err
	}
	return j, nil
}

// GetNext 获取下一个待处理任务（任意类型）
func (s *Service) GetNext() (*Job, error) {
	return s.repo.GetNextPending("")
}

func (s *Service) GetNextByType(jobType string) (*Job, error) {
	return s.repo.GetNextPending(jobType)
}

// Complete 标记任务完成
func (s *Service) Complete(id uint, result string) error {
	return s.repo.UpdateStatus(id, StatusDone, result, "")
}

// Fail 标记任务失败
func (s *Service) Fail(id uint, errMsg string) error {
	return s.repo.UpdateStatus(id, StatusFailed, "", errMsg)
}
