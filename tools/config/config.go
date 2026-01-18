package config

import (
	"ferry/pkg/logger"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

var cfgDatabase *viper.Viper
var cfgRedis *viper.Viper
var cfgApplication *viper.Viper
var cfgJwt *viper.Viper
var cfgSsl *viper.Viper
var cfgOpenAuth *viper.Viper

// ConfigSetup 载入配置文件
func ConfigSetup(path string) {
	viper.SetConfigFile(path)
	content, err := os.ReadFile(path)
	if err != nil {
		logger.Fatal(fmt.Sprintf("Read config file fail: %s", err.Error()))
	}

	//Replace environment variables
	err = viper.ReadConfig(strings.NewReader(os.ExpandEnv(string(content))))
	if err != nil {
		logger.Fatal(fmt.Sprintf("Parse config file fail: %s", err.Error()))
	}

	// 数据库初始化
	cfgDatabase = viper.Sub("settings.database")
	if cfgDatabase == nil {
		panic("config not found settings.database")
	}
	DatabaseConfig = InitDatabase(cfgDatabase)

	// Redis初始化
	cfgRedis = viper.Sub("settings.redis")
	if cfgRedis == nil {
		panic("config not found settings.redis")
	}
	RedisConfig = InitRedis(cfgRedis)

	// 启动参数
	cfgApplication = viper.Sub("settings.application")
	if cfgApplication == nil {
		panic("config not found settings.application")
	}
	ApplicationConfig = InitApplication(cfgApplication)

	// Jwt初始化
	cfgJwt = viper.Sub("settings.jwt")
	if cfgJwt == nil {
		panic("config not found settings.jwt")
	}
	JwtConfig = InitJwt(cfgJwt)

	// ssl 配置
	cfgSsl = viper.Sub("settings.ssl")
	if cfgSsl == nil {
		panic("config not found settings.ssl")
	}
	SslConfig = InitSsl(cfgSsl)

	// OpenAuth初始化
	cfgOpenAuth = viper.Sub("settings.openauth")
	if cfgOpenAuth == nil {
		panic("config not found settings.openauth")
	}
	OpenAuthConfig = InitOpenAuth(cfgOpenAuth)

	// 日志配置
	logger.Init()
}

func SetConfig(configPath string, key string, value interface{}) {
	viper.AddConfigPath(configPath)
	viper.Set(key, value)
	_ = viper.WriteConfig()
}
