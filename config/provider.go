// Package config 提供应用配置的加载、验证和访问。
//
// Provider 抽象允许在测试中注入假配置，替代外部 TOML 文件依赖。
package config

// Provider 配置提供者接口，抽象全局配置访问。
//
// 实现：
//   - GetConfig() 返回当前加载的配置实例。
//   - SetForTesting() 在测试中直接注入配置（仅用于测试）。
type Provider interface {
	GetConfig() *Config
}

// defaultProvider 基于全局 currentConfig 的默认实现。
type defaultProvider struct{}

func (defaultProvider) GetConfig() *Config {
	ensureInitialized()
	return &currentConfig
}

// NewProvider 创建基于全局配置的 Provider 实例。
//
// 必须先调用 Init()，否则返回 nil。
func NewProvider() Provider {
	return defaultProvider{}
}
