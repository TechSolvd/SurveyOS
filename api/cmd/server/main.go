package main

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/TechSolvd/SurveyOS/api/internal/config"
	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/TechSolvd/SurveyOS/api/internal/server"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("Server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	slog.Info("Database connected")

	if len(os.Args) > 1 {
		if os.Args[1] != "bootstrap" || cfg.Bootstrap.Subject == "" || cfg.Bootstrap.Name == "" || cfg.Bootstrap.Email == "" || cfg.Bootstrap.Initials == "" {
			return errors.New("invalid bootstrap configuration")
		}
		return server.Bootstrap(context.Background(), db, cfg.Bootstrap)
	}
	srv := server.New(db, cfg.Kinde, cfg.ConfigKey, cfg.ClamAVEnabled)
	if cfg.HTTPAddr != "" {
		srv.Addr = cfg.HTTPAddr
	}
	slog.Info("Starting server", "address", srv.Addr)
	return srv.ListenAndServe()
}
