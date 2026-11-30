package config

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server   Server
	Log      Log
	Database Database
	Cache    Cache
}

type Server struct {
	Addr            string
	ReadTimeout     time.Duration `mapstructure:"read_timeout"`
	WriteTimeout    time.Duration `mapstructure:"write_timeout"`
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
	GinMode         string `mapstructure:"gin_mode"`
}

type Log struct {
	Level  string
	Format string
}

type Database struct {
	DSN             string
	MaxConns        int32 `mapstructure:"max_conns"`
	MinConns        int32 `mapstructure:"min_conns"`
	MaxConnLifetime time.Duration `mapstructure:"max_conn_lifetime"`
	AutoMigrate     bool `mapstructure:"auto_migrate"`
	MigrationsDir   string `mapstructure:"migrations_dir"`
}

type Cache struct {
	Driver     string
	Addr       string
	Password   string
	DB         int
	DefaultTTL time.Duration `mapstructure:"default_ttl"`
}

// Load reads config.yaml from the working directory and applies KNOVA_ environment overrides.
func Load() (Config, error) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./configs")
	v.SetEnvPrefix("KNOVA")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AllowEmptyEnv(true)
	v.AutomaticEnv()
	defaults := map[string]any{
		"server.addr": "127.0.0.1:8080",
		"server.read_timeout": "10s",
		"server.write_timeout": "30s",
		"server.shutdown_timeout": "10s",
		"server.gin_mode": "debug",
		"log.level": "info",
		"log.format": "json",
		"database.dsn": "postgres://knova:knova_dev@localhost:5432/knova?sslmode=disable",
		"database.max_conns": 20,
		"database.min_conns": 2,
		"database.max_conn_lifetime": "30m",
		"database.auto_migrate": true,
		"database.migrations_dir": "contracts/sql",
		"cache.driver": "redis",
		"cache.addr": "localhost:6379",
		"cache.password": "",
		"cache.db": 0,
		"cache.default_ttl": "10m",
	}
	for key, value := range defaults {
		v.SetDefault(key, value)
	}
	var cfg Config
	if err := v.ReadInConfig(); err != nil {
		var missing viper.ConfigFileNotFoundError
		if !errors.As(err, &missing) {
			return cfg, fmt.Errorf("read config: %w", err)
		}
	}
	if err := v.Unmarshal(&cfg); err != nil {
		return cfg, fmt.Errorf("decode config: %w", err)
	}
	return cfg, cfg.validate()
}

func (c Config) validate() error {
	if c.Server.Addr == "" || c.Server.ReadTimeout <= 0 || c.Server.WriteTimeout <= 0 || c.Server.ShutdownTimeout <= 0 {
		return errors.New("server requires an address and positive timeouts")
	}
	switch c.Server.GinMode {
	case "debug", "release", "test":
	default:
		return errors.New("server.gin_mode must be debug, release, or test")
	}
	if c.Database.DSN == "" || c.Database.MinConns < 0 || c.Database.MaxConns < 1 ||
		c.Database.MinConns > c.Database.MaxConns || c.Database.MaxConnLifetime <= 0 {
		return errors.New("invalid database DSN or pool settings")
	}
	if c.Database.AutoMigrate && c.Database.MigrationsDir == "" {
		return errors.New("database.migrations_dir is required for auto migration")
	}
	switch c.Cache.Driver {
	case "memory":
	case "redis":
		if c.Cache.Addr == "" || c.Cache.DB < 0 {
			return errors.New("Redis requires an address and nonnegative database index")
		}
	default:
		return errors.New("cache.driver must be redis or memory")
	}
	if c.Cache.DefaultTTL <= 0 {
		return errors.New("cache.default_ttl must be positive")
	}
	return nil
}
