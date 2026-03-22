package system_config

import (
	"time"

	"gorm.io/gorm"
)

// SystemConfig 系统配置表，value 存明文或 AES 加密后的 base64
type SystemConfig struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Key       string         `gorm:"size:128;uniqueIndex;not null" json:"key"`
	Value     string         `gorm:"type:text" json:"-"` // 不暴露给 JSON，由 service 处理
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 表名
func (SystemConfig) TableName() string {
	return "system_config"
}
