package postgres

import (
	"fmt"
	"ride-hail/pkg/utils"
)

type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

func LoadPostgresConfig() (Config, error) {
	return Config{
		Host:     utils.GetEnv("POSTGRES_HOST", "localhost"),
		Port:     utils.GetEnv("POSTGRES_PORT", "5432"),
		User:     utils.GetEnv("POSTGRES_USER", "postgres"),
		Password: utils.GetEnv("POSTGRES_PASSWORD", "postgres"),
		DBName:   utils.GetEnv("POSTGRES_DB", "wmp"),
	}, nil
}

func (c Config) ConnString() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		c.User, c.Password, c.Host, c.Port, c.DBName)
}
