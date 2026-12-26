package main

import (
	"log/slog"
	"os"

	"github.com/ricardomqj/page-visitors-go/internal/visitors"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config{
		addr: ":8080",
	}

	app := application{
		config: cfg,
		store:  visitors.NewStore(),
	}

	if err := app.run(app.mount()); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
