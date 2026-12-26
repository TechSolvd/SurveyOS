package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres:///surveyos_test")
	t.Setenv("ORIGIN", "https://localhost")
	t.Setenv("CONFIG_KEY", "short")
	if _, err := Load(); err == nil {
		t.Fatal("accepted a short key")
	}
	t.Setenv("CONFIG_KEY", "0123456789abcdef0123456789abcdef")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Origin != "https://localhost" || cfg.DatabaseURL != "postgres:///surveyos_test" {
		t.Fatal("unexpected connection settings")
	}
}
