package config

import (
	"fmt"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type (
	Config struct {
		Environment string          `yaml:"environment" env:"APP_ENV" env-default:"dev"`
		LogLevel    string          `yaml:"log_level" env-default:"info"`
		LogSource   bool            `yaml:"log_source" env-default:"false"`
		Postgres    PostgresConfig
		Http        HttpConfig
		Limiter     LimiterConfig
	}

	HttpConfig struct {
		Host               string        `yaml:"host" env:"HOST" env-default:"localhost"`
		Port               string        `yaml:"port" env:"PORT" env-default:"9010"`
		ReadTimeout        time.Duration `yaml:"read_timeout" env:"READ_TIMEOUT" env-default:"10s"`
		WriteTimeout       time.Duration `yaml:"write_timeout" env:"WRITE_TIMEOUT" env-default:"10s"`
		MaxHeaderMegabytes int           `yaml:"max_header_bytes" env-default:"1"`
	}

	PostgresConfig struct {
		Host     string `yaml:"host" env:"POSTGRES_HOST" env-default:"127.0.0.1"`
		Port     string `yaml:"port" env:"POSTGRES_PORT" env-default:"5432"`
		Username string `yaml:"username" env:"POSTGRES_NAME" env-default:"postgres"`
		Password string `yaml:"password" env:"POSTGRES_PASSWORD"`
		DbName   string `yaml:"db_name" env:"POSTGRES_DB" env-default:"signatures"`
		SSLMode  string `yaml:"ssl_mode" env:"POSTGRES_SSL" env-default:"disable"`
	}

	LimiterConfig struct {
		RPS   int           `yaml:"rps" env:"RPS" env-default:"10"`
		Burst int           `yaml:"burst" env:"BURST" env-default:"30"`
		TTL   time.Duration `yaml:"ttl" env:"TTL" env-default:"10m"`
	}
)

func Init(path string) (*Config, error) {
	var conf Config

	if err := cleanenv.ReadConfig(path, &conf); err != nil {
		return nil, fmt.Errorf("failed to read config file. error: %w", err)
	}

	// if err := cleanenv.ReadEnv(&conf); err != nil {
	// 	return nil, fmt.Errorf("failed to read env file. error: %w", err)
	// }

	return &conf, nil
}
