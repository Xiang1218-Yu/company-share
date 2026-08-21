package config

import (
	"fmt"

	"github.com/spf13/viper"
)

// Config 持有应用运行所需的全部配置项。
// 单一职责：仅负责配置值的容器，不包含加载逻辑。
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Log      LogConfig      `mapstructure:"log"`
}

type ServerConfig struct {
	Port         string `mapstructure:"port"`
	ReadTimeout  int    `mapstructure:"read_timeout"`  // 秒
	WriteTimeout int    `mapstructure:"write_timeout"` // 秒
	IdleTimeout  int    `mapstructure:"idle_timeout"`  // 秒
}

type DatabaseConfig struct {
	Type string `mapstructure:"type"` // sqlite | postgres
	DSN  string `mapstructure:"dsn"`
}

type JWTConfig struct {
	Secret      string `mapstructure:"secret"`
	ExpireHours int    `mapstructure:"expire_hours"`
}

type LogConfig struct {
	Level  string `mapstructure:"level"`  // debug | info | warn | error
	Format string `mapstructure:"format"` // json | console
}

// Load 从环境变量（优先）与默认值装配配置。
// 单一职责：读取与校验配置，不初始化任何具体组件。
//
// 实现说明：Viper 在同时使用 SetDefault + AutomaticEnv + Unmarshal 时存在已知缺陷——
// 当某嵌套 map 已存在但缺失某个子键（如设了 jwt.expire_hours 却没设 jwt.secret）时，
// Unmarshal 不会回退到环境变量取值。因此这里对所有环境变量显式 BindEnv，确保可靠。
func Load() (*Config, error) {
	v := viper.New()

	// 默认值
	v.SetDefault("server.port", "8080")
	v.SetDefault("server.read_timeout", 15)
	v.SetDefault("server.write_timeout", 15)
	v.SetDefault("server.idle_timeout", 60)
	v.SetDefault("database.type", "sqlite")
	v.SetDefault("database.dsn", "./data.db")
	v.SetDefault("jwt.expire_hours", 24)
	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "console")

	// 显式绑定环境变量（config key → 环境变量名）
	envBindings := map[string]string{
		"server.port":          "SERVER_PORT",
		"server.read_timeout":  "SERVER_READ_TIMEOUT",
		"server.write_timeout": "SERVER_WRITE_TIMEOUT",
		"server.idle_timeout":  "SERVER_IDLE_TIMEOUT",
		"database.type":        "DB_TYPE",
		"database.dsn":         "DB_DSN",
		"jwt.secret":           "JWT_SECRET",
		"jwt.expire_hours":     "JWT_EXPIRE_HOURS",
		"log.level":            "LOG_LEVEL",
		"log.format":           "LOG_FORMAT",
	}
	for key, env := range envBindings {
		if err := v.BindEnv(key, env); err != nil {
			return nil, fmt.Errorf("绑定环境变量 %s 失败: %w", env, err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) validate() error {
	if c.JWT.Secret == "" {
		return fmt.Errorf("JWT_SECRET 未设置：请通过环境变量配置 JWT_SECRET")
	}
	if c.Database.Type != "sqlite" && c.Database.Type != "postgres" {
		return fmt.Errorf("不支持的数据库类型: %s", c.Database.Type)
	}
	return nil
}

// Server timeout values are runtime lifecycle configuration.
