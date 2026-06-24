package config

// SetForTesting 直接注入测试配置，避免测试依赖真实配置文件。
// 仅用于单元测试场景。
func SetForTesting(cfg Config) {
	applyDefaults(&cfg)
	currentConfig = cfg
	markLoaded()
}
