package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"oomly/internal/config"
	"oomly/internal/transport/http/middleware"
	"oomly/internal/usecase/calendars"
	"oomly/internal/usecase/users"
	"oomly/pkg/requestid"
	"oomly/pkg/validate"

	v1 "oomly/internal/transport/http/v1"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Server struct {
	http *http.Server
}

func NewServer(c *config.Config, userUseCase *users.UseCase, calendarUseCase *calendars.UseCase, checkReadiness func(context.Context) error) *Server {
	e := echo.New()

	e.HTTPErrorHandler = ErrorHandler
	e.IPExtractor = echo.ExtractIPDirect()
	e.Validator = validate.New()

	e.Use(requestid.New)
	e.Use(middleware.Metrics)
	e.Use(middleware.LogCompleted)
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
		if checkReadiness != nil {
			if err := checkReadiness(c.Request().Context()); err != nil {
				return c.String(http.StatusServiceUnavailable, "database unavailable")
			}
		}
		return readiness(c)
	})
	e.GET("/metrics", echo.WrapHandler(promhttp.Handler()))

	api := e.Group("/api")
	v1Group := api.Group("/v1")
	v1Router := v1.NewRouter(userUseCase, calendarUseCase)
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
