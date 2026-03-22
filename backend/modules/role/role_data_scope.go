package role

import "time"

type RoleDataScope struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	RoleID     uint      `gorm:"index" json:"role_id"`
	ScopeType  string    `gorm:"size:20;not null" json:"scope_type"` // all | dept | self
	ScopeValue string    `gorm:"size:255" json:"scope_value"`
	CreatedAt  time.Time `json:"created_at"`
}

func (RoleDataScope) TableName() string {
	return "role_data_scopes"
}
