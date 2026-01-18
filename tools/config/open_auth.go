package config

import "github.com/spf13/viper"

// ClientConfig 应用密钥配置
type ClientConfig struct {
	Secret      string `mapstructure:"secret"`
	IdentityKey int    `mapstructure:"identityKey"`
	RoleKey     string `mapstructure:"roleKey"`
}

// OpenAuth 开放认证配置
type OpenAuth struct {
	Clients         map[string]*ClientConfig `mapstructure:"clients"`
	Timeout         int64                    `mapstructure:"timeout"`
	NonceExpireTime int64                    `mapstructure:"nonceexpiretime"`
}

// InitOpenAuth 初始化开放认证配置
func InitOpenAuth(cfg *viper.Viper) *OpenAuth {
	openAuth := &OpenAuth{
		Clients:         make(map[string]*ClientConfig),
		Timeout:         cfg.GetInt64("timeout"),
		NonceExpireTime: cfg.GetInt64("nonceexpiretime"),
	}

	// 获取所有的appkey配置
	appKeys := cfg.GetStringMap("clients")
	for appKey, config := range appKeys {
		if configMap, ok := config.(map[string]interface{}); ok {
			appKeyConfig := &ClientConfig{
				Secret:      configMap["secret"].(string),
				IdentityKey: configMap["identitykey"].(int),
				RoleKey:     configMap["rolekey"].(string),
			}
			openAuth.Clients[appKey] = appKeyConfig
		}
	}

	return openAuth
}

var OpenAuthConfig = new(OpenAuth)
