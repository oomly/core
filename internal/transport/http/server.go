package http

import (
	"context"
	"errors"
	"fmt"
	"grow-together/internal/config"
	"grow-together/internal/db"
	"grow-together/internal/transport/http/middleware"
	"grow-together/pkg/requestid"
	"grow-together/pkg/requestlog"
	"log/slog"
	"net/http"

	v1 "grow-together/internal/transport/http/v1"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Server struct {
	http *http.Server
}

func NewServer(c *config.Config, database *db.DB) *Server {
	e := echo.New()

	e.HTTPErrorHandler = ErrorHandler
	e.IPExtractor = echo.ExtractIPDirect()

	e.Use(requestid.New)
	e.Use(middleware.Metrics)
	e.Use(requestlog.Completed)
	e.Use(respondToErrors)
	e.Use(middleware.Recover)
	if c.Env == config.EnvLocal || c.Env == config.EnvDevelopment {
		e.Use(echomw.CORS())
	}
	e.Use(middleware.BodyLimit("4M"))
	e.Use(middleware.RateLimit())
	e.Use(middleware.Timeout(c.Server.Timeout))
	e.Pre(echomw.RemoveTrailingSlash())

	e.GET("/liveness", liveness)
	e.GET("/readiness", func(c echo.Context) error {
		if database != nil {
			if err := database.Ping(c.Request().Context()); err != nil {
				return c.String(http.StatusServiceUnavailable, "database unavailable")
			}
		}
		return readiness(c)
	})
	e.GET("/metrics", echo.WrapHandler(promhttp.Handler()))

	api := e.Group("/api")
	v1Group := api.Group("/v1")
	v1Router := v1.NewRouter(database)
	v1Router.Register(v1Group)

	return &Server{
		http: &http.Server{
			Addr:         c.Server.Address,
			Handler:      e,
			ReadTimeout:  c.Server.Timeout,
			WriteTimeout: c.Server.Timeout,
			IdleTimeout:  c.Server.IdleTimeout,
		},
	}
}

// Handler returns the underlying http.Handler, useful for testing.
func (s *Server) Handler() http.Handler {
	return s.http.Handler
}

func (s *Server) Run() error {
	slog.Info("server started", slog.String("address", s.http.Addr))

	if err := s.http.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("http server: %w", err)
	}

	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	slog.Info("shutting down...")

	if err := s.http.Shutdown(ctx); err != nil {
		return fmt.Errorf("http server shutdown: %w", err)
	}

	slog.Info("server stopped")
	return nil
}
