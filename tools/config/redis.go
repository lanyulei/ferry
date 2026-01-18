package config

import (
	"github.com/spf13/viper"
)

type Redis struct {
	Addr string
	Host string
	Pwd  string
	DB   int
}

func InitRedis(cfg *viper.Viper) *Redis {
	return &Redis{
		Addr: cfg.GetString("addr"),
		Host: cfg.GetString("host"),
		Pwd:  cfg.GetString("pwd"),
		DB:   cfg.GetInt("db"),
	}
}

var RedisConfig = new(Redis)
