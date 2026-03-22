package expectation

import (
	"time"
)

type Expectation struct {
	ID            uint                 `gorm:"primaryKey" json:"id"`
	UserID        uint                 `gorm:"index;not null" json:"user_id"`
	Title         string               `gorm:"size:255;not null" json:"title"`
	Description   string               `gorm:"type:text" json:"description"`
	Priority      int                  `gorm:"default:0" json:"priority"`
	Status        int                  `gorm:"default:0" json:"status"`
	ProjectName   string               `gorm:"size:100" json:"project_name"`
	ParentID      *uint                `gorm:"index" json:"parent_id"`
	CreatedAt     time.Time            `json:"created_at"`
	UpdatedAt     time.Time            `json:"updated_at"`
	DeletedAt     *time.Time           `gorm:"index" json:"-"`
	SubTasks      []ExpectationSubtask `gorm:"foreignKey:ExpectationID" json:"sub_tasks,omitempty"`
}

func (Expectation) TableName() string {
	return "expectations"
}
