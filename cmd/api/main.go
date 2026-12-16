package main

import (
	"log/slog"
	"oomly/internal/app"
	"oomly/internal/config"
	"oomly/pkg/log/sl"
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
