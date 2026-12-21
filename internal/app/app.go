package app

import (
	"context"
	"fmt"
	"log/slog"
	"oomly/internal/config"
	"oomly/internal/db"
	"oomly/internal/log"
	"oomly/internal/usecase/calendars"
	"oomly/internal/usecase/users"
	"oomly/internal/version"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpserver "oomly/internal/transport/http"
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

	userUseCase := users.New(database)
	server := httpserver.NewServer(a.config, userUseCase, calendars.New(database), database.Ping)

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
