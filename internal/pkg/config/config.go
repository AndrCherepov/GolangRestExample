package config

import (
	"github.com/caarlos0/env/v6"
	"github.com/joho/godotenv"
)

func New[T any](extraEnvFile string, cfg *T) error {
	if len(extraEnvFile) > 0 {
		err := godotenv.Load(extraEnvFile)
		if err != nil {
			return err
		}
	}

	err := env.Parse(cfg)
	if err != nil {
		return err
	}

	return nil
}
