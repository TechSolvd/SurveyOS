// Package config reads the environment supplied by Doppler.
package config

import (
	"errors"
	"os"

	"github.com/TechSolvd/SurveyOS/api/internal/auth"
	"github.com/TechSolvd/SurveyOS/api/internal/database"
)

type Config struct {
	DatabaseURL string
	ConfigKey   string
	Kinde       auth.Kinde
	Bootstrap   database.BootstrapParams
}

func Load() (Config, error) {
	cfg := Config{DatabaseURL: os.Getenv("DATABASE_URL")}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	cfg.ConfigKey = os.Getenv("CONFIG_KEY")
	cfg.Kinde = auth.Kinde{
		Issuer:   os.Getenv("KINDE_ISSUER"),
		ClientID: os.Getenv("KINDE_CLIENT_ID"),
		Secret:   os.Getenv("KINDE_CLIENT_SECRET"),
		Callback: os.Getenv("KINDE_CALLBACK_URL"),
	}
	cfg.Bootstrap = database.BootstrapParams{
		Subject:  os.Getenv("BOOTSTRAP_SUBJECT"),
		Name:     os.Getenv("BOOTSTRAP_NAME"),
		Initials: os.Getenv("BOOTSTRAP_INITIALS"),
		Email:    os.Getenv("BOOTSTRAP_EMAIL"),
	}
	return cfg, nil
}
