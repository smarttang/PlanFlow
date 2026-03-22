package system_config

import (
	"encoding/base64"
	"strings"

	"gorm.io/gorm"

	"planflow/config"
)

// GetAll 获取所有配置，敏感项返回掩码或空
func GetAll() ([]ConfigItem, error) {
	var rows []SystemConfig
	if err := config.DB.Order("`key`").Find(&rows).Error; err != nil {
		return nil, err
	}
	encKey := GetEncryptionKey()
	out := make([]ConfigItem, 0, len(rows))
	for _, r := range rows {
		val := r.Value
		if SensitiveKeys[r.Key] {
			if r.Value != "" {
				val = "********" // 敏感项返回掩码表示已有值
			} else {
				val = ""
			}
		} else if encKey != "" && looksEncrypted(r.Value) {
			if dec, err := DecryptValue(r.Value, encKey); err == nil {
				val = dec
			}
		}
		out = append(out, ConfigItem{Key: r.Key, Value: val})
	}
	return out, nil
}

// looksEncrypted 简单判断是否为 base64 密文（可用于尝试解密）
func looksEncrypted(s string) bool {
	if len(s) < 16 {
		return false
	}
	_, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	return err == nil
}

// SMTPConfigForWorker Worker 调用的 SMTP 配置（含解密后的密码）
type SMTPConfigForWorker struct {
	Host     string `json:"smtp_host"`
	Port     string `json:"smtp_port"`
	User     string `json:"smtp_user"`
	Password string `json:"smtp_password"`
	From     string `json:"smtp_from"`
}

// GetSMTPForWorker 获取 SMTP 配置供 Worker 使用，敏感项解密后返回
func GetSMTPForWorker() (*SMTPConfigForWorker, error) {
	keys := []string{"smtp_host", "smtp_port", "smtp_user", "smtp_password", "smtp_from"}
	m := make(map[string]string)
	for _, k := range keys {
		var row SystemConfig
		if err := config.DB.Where("`key` = ?", k).First(&row).Error; err == nil {
			val := row.Value
			if SensitiveKeys[k] && val != "" {
				if dec, err := DecryptValue(val, GetEncryptionKey()); err == nil {
					val = dec
				}
			}
			m[k] = val
		}
	}
	return &SMTPConfigForWorker{
		Host:     m["smtp_host"],
		Port:     m["smtp_port"],
		User:     m["smtp_user"],
		Password: m["smtp_password"],
		From:     m["smtp_from"],
	}, nil
}

// UpdateItems 批量更新配置，敏感项用 AES 加密存储
func UpdateItems(items []ConfigItem) error {
	encKey := GetEncryptionKey()
	for _, it := range items {
		if it.Key == "" {
			continue
		}
		val := it.Value
		// 若前端传 ******** 表示不修改敏感项，保留原值
		if SensitiveKeys[it.Key] && val == "********" {
			var row SystemConfig
			if err := config.DB.Where("`key` = ?", it.Key).First(&row).Error; err == nil {
				continue
			}
			val = "" // 不存在则存空
		} else if SensitiveKeys[it.Key] && val != "" {
			enc, err := EncryptValue(val, encKey)
			if err != nil {
				return err
			}
			val = enc
		}
		var row SystemConfig
		err := config.DB.Where("`key` = ?", it.Key).First(&row).Error
		if err == gorm.ErrRecordNotFound {
			if err := config.DB.Create(&SystemConfig{Key: it.Key, Value: val}).Error; err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		row.Value = val
		if err := config.DB.Save(&row).Error; err != nil {
			return err
		}
	}
	return nil
}
