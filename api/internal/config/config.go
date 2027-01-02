// Package config reads the environment supplied by Doppler.
package config

import (
	"errors"
	"os"

	"github.com/TechSolvd/SurveyOS/api/internal/auth"
	"github.com/TechSolvd/SurveyOS/api/internal/database"
)

type Config struct {
	DatabaseURL   string
	ConfigKey     string
	ClamAVEnabled bool
	Kinde         auth.Kinde
	Bootstrap     database.BootstrapParams
}

func Load() (Config, error) {
	cfg := Config{DatabaseURL: os.Getenv("DATABASE_URL")}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	switch os.Getenv("CLAMAV_ENABLED") {
	case "", "true":
		cfg.ClamAVEnabled = true
	case "false":
		cfg.ClamAVEnabled = false
	default:
		return Config{}, errors.New("CLAMAV_ENABLED must be true or false")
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
