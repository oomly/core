package main

import (
	"oomly/internal/config"
	"oomly/internal/pkg/app"
	"oomly/pkg/log/sl"
	"log/slog"
	"os"
)

func main() {
	c, err := config.Load()
	if err != nil {
		slog.Error("invalid startup configuration", sl.Err(err))
		os.Exit(1)
	}
	a := app.New(c)

	if err := a.Run(); err != nil {
		slog.Error("application error", sl.Err(err))
		os.Exit(1)
	}
}
