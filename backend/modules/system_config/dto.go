package system_config

// ConfigItem 配置项（请求/响应）
type ConfigItem struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// UpdateConfigDTO 批量更新配置
type UpdateConfigDTO struct {
	Items []ConfigItem `json:"items"`
}
