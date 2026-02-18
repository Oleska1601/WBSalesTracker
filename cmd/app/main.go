package main

import (
	"log/slog"

	"github.com/Oleska1601/WBSalesTracker/config"
	"github.com/Oleska1601/WBSalesTracker/internal/app"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		slog.Error("main config.New", slog.Any("error", err))
		return
	}

	app.Run(cfg)
}
