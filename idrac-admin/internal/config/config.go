package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	App    AppConfig    `mapstructure:"app"`
	MySQL  MySQLConfig  `mapstructure:"mysql"`
	Redis  RedisConfig  `mapstructure:"redis"`
	JWT    JWTConfig    `mapstructure:"jwt"`
	Crypto CryptoConfig `mapstructure:"crypto"`
	Log    LogConfig    `mapstructure:"log"`
	TSDB   TSDBConfig   `mapstructure:"tsdb"`
}

// TSDBConfig 时序存储
type TSDBConfig struct {
	// driver: mysql | victoria，留空 = mysql
	Driver   string `mapstructure:"driver"`
	Victoria struct {
		BaseURL  string `mapstructure:"base_url"`
		Username string `mapstructure:"username"`
		Password string `mapstructure:"password"`
		Timeout  int    `mapstructure:"timeout"`
		Step     int    `mapstructure:"step"`
	} `mapstructure:"victoria"`
}

type AppConfig struct {
	Name              string `mapstructure:"name"`
	Mode              string `mapstructure:"mode"`
	Port              int    `mapstructure:"port"`
	AdminInitPassword string `mapstructure:"admin_init_password"`
	// 单机内嵌采集：每 collect_interval 分钟自动遍历所有服务器跑一次硬件采集。
	// 0 = 禁用（独立 scheduler 进程负责采集）；推荐 10
	CollectInterval int `mapstructure:"collect_interval"`
}

type MySQLConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	Username        string `mapstructure:"username"`
	Password        string `mapstructure:"password"`
	Database        string `mapstructure:"database"`
	Charset         string `mapstructure:"charset"`
	ParseTime       bool   `mapstructure:"parse_time"`
	Loc             string `mapstructure:"loc"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
}

func (m MySQLConfig) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=%t&loc=%s",
		m.Username, m.Password, m.Host, m.Port, m.Database,
		m.Charset, m.ParseTime, m.Loc,
	)
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

func (r RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

type JWTConfig struct {
	Secret        string `mapstructure:"secret"`
	AccessExpire  int64  `mapstructure:"access_expire"`
	RefreshExpire int64  `mapstructure:"refresh_expire"`
}

type CryptoConfig struct {
	Key string `mapstructure:"key"`
}

type LogConfig struct {
	Level string `mapstructure:"level"`
	File  string `mapstructure:"file"`
}

var global *Config

func Load(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")

	v.SetEnvPrefix("IDRAC")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	bindEnv(v)

	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	global = cfg
	return cfg, nil
}

func Get() *Config {
	return global
}

func bindEnv(v *viper.Viper) {
	keys := []string{
		"app.name",
		"app.mode",
		"app.port",
		"app.admin_init_password",
		"app.collect_interval",
		"mysql.host",
		"mysql.port",
		"mysql.username",
		"mysql.password",
		"mysql.database",
		"mysql.charset",
		"mysql.parse_time",
		"mysql.loc",
		"mysql.max_idle_conns",
		"mysql.max_open_conns",
		"mysql.conn_max_lifetime",
		"redis.host",
		"redis.port",
		"redis.password",
		"redis.db",
		"redis.pool_size",
		"jwt.secret",
		"jwt.access_expire",
		"jwt.refresh_expire",
		"crypto.key",
		"log.level",
		"log.file",
		"tsdb.driver",
		"tsdb.victoria.base_url",
		"tsdb.victoria.username",
		"tsdb.victoria.password",
		"tsdb.victoria.timeout",
		"tsdb.victoria.step",
	}
	for _, key := range keys {
		_ = v.BindEnv(key)
	}
}
