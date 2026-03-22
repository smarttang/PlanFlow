package expectation

type CreateDTO struct {
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	Priority      int      `json:"priority"`
	ProjectName   string   `json:"project_name"`
	ParentID      *uint    `json:"parent_id"`
	HasSubTasks   bool     `json:"has_sub_tasks"`
	SubTaskTitles []string `json:"sub_task_titles"`
}

type UpdateDTO struct {
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	Priority      int      `json:"priority"`
	ProjectName   string   `json:"project_name"`
	Status        int      `json:"status"`
	HasSubTasks   bool     `json:"has_sub_tasks"`
	SubTaskTitles []string `json:"sub_task_titles"`
}
