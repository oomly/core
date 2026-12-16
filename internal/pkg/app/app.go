package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"grow-together/internal/config"
	"grow-together/internal/db"
	"grow-together/internal/version"
	"grow-together/pkg/log"

	httpserver "grow-together/internal/transport/http"
)

type App struct {
	config *config.Config
}

func New(config *config.Config) *App {
	return &App{config}
}

func (a *App) Run() error {
	log.InitDefault(a.config.Env)

	slog.Info("server starting...", slog.Group("revision", version.CommitAttr, version.BranchAttr))

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 5*time.Second)
	database, err := db.Open(startupCtx, a.config.DatabaseURL)
	cancelStartup()
	if err != nil {
		return err
	}
	defer database.Close()

	server := httpserver.NewServer(a.config, database)

	errch := make(chan error, 1)
	go func() {
		errch <- server.Run()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(quit)

	select {
	case err := <-errch:
		return fmt.Errorf("server failed: %w", err)
	case <-quit:
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}

	return nil
}
