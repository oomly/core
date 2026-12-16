package main

import (
	"log/slog"
	"os"

	"grow-together/internal/config"
	"grow-together/internal/pkg/app"
	"grow-together/pkg/log/sl"
)

func main() {
	c := config.MustLoad()
	a := app.New(c)

	if err := a.Run(); err != nil {
		slog.Error("application error", sl.Err(err))
		os.Exit(1)
	}
}
