package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

type (
	Config struct {
		HTTP http
		DB   db
		JWT  jwt
	}

	http struct {
		Port string `env:"HTTP_PORT,required"`
	}

	db struct {
		Path          string `env:"DB_PATH,required"`
		MigrationsDir string `env:"MIGRATIONS_DIR" envDefault:"migrations"`
	}

	jwt struct {
		Secret      string        `env:"JWT_SECRET,required"`
		Issuer      string        `env:"JWT_ISSUER"       envDefault:"Marketplace"`
		Audience    string        `env:"JWT_AUDIENCE"     envDefault:"MarketplaceClient"`
		TokenExpiry time.Duration `env:"JWT_TOKEN_EXPIRY" envDefault:"8h"`
	}
)

func NewConfig() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}

	return cfg, nil
}
