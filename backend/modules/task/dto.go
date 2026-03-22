package task

import "time"

type CreateDTO struct {
	ExpectationID *uint      `json:"expectation_id"`
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	PlanStartAt   *time.Time `json:"plan_start_at"`
	PlanEndAt     *time.Time `json:"plan_end_at"`
	PlanWeek      string     `json:"plan_week"`
	ProjectName   string     `json:"project_name"`
}

type UpdateDTO struct {
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	PlanStartAt  *time.Time `json:"plan_start_at"`
	PlanEndAt    *time.Time `json:"plan_end_at"`
	PlanWeek     string     `json:"plan_week"`
	ProjectName  string     `json:"project_name"`
	Status       int        `json:"status"`
}
