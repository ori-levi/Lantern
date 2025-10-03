package main

import (
	"log/slog"
	"github.com/ori-levi/Lantern/go/lantern"
)

func main() {
	cfg, err := lantern.LoadConfig("../../config.example.json")
	if err != nil { panic(err) }
	log := lantern.NewLogger(cfg)
	log.Info("Lantern started",
		slog.String("trace.id", "abc123"),
		slog.String("user.id", "u-42"),
	)
}
