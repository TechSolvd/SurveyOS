// Package config reads SurveyOS settings from the process environment.
package config

import (
	"errors"
	"os"
)

type Config struct {
	DatabaseURL string
	Origin      string
	Key         []byte
}

func Load() (Config, error) {
	cfg := Config{DatabaseURL: os.Getenv("DATABASE_URL"), Origin: os.Getenv("ORIGIN"), Key: []byte(os.Getenv("CONFIG_KEY"))}
	if cfg.DatabaseURL == "" || cfg.Origin == "" || len(cfg.Key) != 32 {
		return Config{}, errors.New("set DATABASE_URL, ORIGIN and a 32-byte CONFIG_KEY")
	}
	return cfg, nil
}

// Bootstrap credentials are only needed when creating the first administrator.
type Bootstrap struct{ Issuer, Client, Secret, Subject string }

func InitialAdmin() Bootstrap {
	return Bootstrap{Issuer: os.Getenv("ISSUER"), Client: os.Getenv("CLIENT_ID"), Secret: os.Getenv("CLIENT_SECRET"), Subject: os.Getenv("ADMIN_SUB")}
}
