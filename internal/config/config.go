package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

const envFileName = ".env"

type S3Config struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	Region    string
	UseSSL    bool
}

type Config struct {
	env *EnvSetting
}

type EnvSetting struct {
	ServerHost string `env:"SERVER_HOST" env-default:"0.0.0.0"`
	ServerPort int    `env:"SERVER_PORT" env-default:"8080"`

	LogLevel  string `env:"LOG_LEVEL" env-default:"info"`
	LogFormat string `env:"LOG_FORMAT" env-default:"text"`

	RateLimitRPS   float64 `env:"RATE_LIMIT_RPS" env-default:"1000"`
	RateLimitBurst int     `env:"RATE_LIMIT_BURST" env-default:"5000"`

	S3Endpoint  string `env:"S3_ENDPOINT" env-default:"localhost:8333"`
	S3AccessKey string `env:"S3_ACCESS_KEY" env-default:"any"`
	S3SecretKey string `env:"S3_SECRET_KEY" env-default:"any"`
	S3Bucket    string `env:"S3_BUCKET" env-default:"users-export"`
	S3Region    string `env:"S3_REGION" env-default:"us-east-1"`
	S3UseSSL    bool   `env:"S3_USE_SSL" env-default:"false"`
}

func Load() (*Config, error) {
	env := &EnvSetting{}

	_, err := os.Stat(envFileName)
	switch {
	case err == nil:
		loadErr := godotenv.Load(envFileName)
		if loadErr != nil {
			return nil, fmt.Errorf("load config file %s: %w", envFileName, loadErr)
		}
	case errors.Is(err, os.ErrNotExist):
	default:
		return nil, fmt.Errorf("stat config file %s: %w", envFileName, err)
	}

	readErr := cleanenv.ReadEnv(env)
	if readErr != nil {
		return nil, fmt.Errorf("read environment: %w", readErr)
	}

	return &Config{env: env}, nil
}

func (c *Config) GetServerAddr() string {
	return net.JoinHostPort(c.env.ServerHost, strconv.Itoa(c.env.ServerPort))
}

func (c *Config) GetLogLevel() string {
	return c.env.LogLevel
}

func (c *Config) GetLogFormat() string {
	return c.env.LogFormat
}

func (c *Config) GetRateLimitRPS() float64 {
	return c.env.RateLimitRPS
}

func (c *Config) GetRateLimitBurst() int {
	return c.env.RateLimitBurst
}

func (c *Config) GetS3Config() S3Config {
	return S3Config{
		Endpoint:  c.env.S3Endpoint,
		AccessKey: c.env.S3AccessKey,
		SecretKey: c.env.S3SecretKey,
		Bucket:    c.env.S3Bucket,
		Region:    c.env.S3Region,
		UseSSL:    c.env.S3UseSSL,
	}
}
