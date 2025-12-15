package main

import (
	"simple-file-server/internal/config"
	httpServer "simple-file-server/internal/http-server"
	"simple-file-server/internal/lib/logger"
	"simple-file-server/internal/lib/logger/sl"
)

func main() {
	cfg := config.MustLoad()
	log := logger.SetupLogger(cfg.Env)

	log.Debug("debug messages are enabled")

	srv, err := httpServer.New(log, cfg)
	if err != nil {
		log.Error("failed to create server", sl.Err(err))
		return
	}

	log.Info("starting file server")
	srv.Start()
}
