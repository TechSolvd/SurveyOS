// Command server starts SurveyOS or establishes its first administrator.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TechSolvd/SurveyOS/api/internal/config"
	"github.com/TechSolvd/SurveyOS/api/internal/handler"
)

func main() {
	if err := run(); err != nil {
		slog.Error("Server stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open database pool: %w", err)
	}
	defer pool.Close()
	if err = pool.Ping(ctx); err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	h := handler.New(pool, cfg)
	if len(os.Args) == 2 && os.Args[1] == "bootstrap" {
		if err = h.Bootstrap(ctx, config.InitialAdmin()); err != nil {
			return fmt.Errorf("bootstrap failed (%T)", err)
		}
		return nil
	}
	srv := http.Server{
		Addr: "127.0.0.1:8080", Handler: h.Routes("../web/dist"),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: time.Minute, WriteTimeout: time.Minute,
	}
	return srv.ListenAndServe()
}
