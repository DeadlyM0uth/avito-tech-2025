package main

import (
	"log/slog"
	"os"

	"github.com/avito-tech/pr-reviewer/internal/run"
)

func main() {
	if err := run.Run(os.Stdout); err != nil {
		slog.Error("Application failed", "error", err)
		os.Exit(1)
	}
}
