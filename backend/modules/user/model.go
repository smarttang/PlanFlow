package user

import (
	"time"
)

type User struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	Username  *string    `gorm:"size:50;uniqueIndex" json:"username"` // 可选，有值时唯一
	Email     string     `gorm:"size:100;index" json:"email"`
	RealName  string     `gorm:"size:100" json:"real_name"`
	Name      string     `gorm:"size:100" json:"name"` // 兼容旧字段，新数据用 RealName
	Password  string     `gorm:"size:255;not null" json:"-"`
	DeptID    *uint      `gorm:"index" json:"dept_id"`
	Status    int        `gorm:"default:1" json:"status"` // 1启用 0禁用
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `gorm:"index" json:"-"`
}

func (User) TableName() string {
	return "users"
}
