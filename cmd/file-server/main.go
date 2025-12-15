package main

import (
	"simple-file-server/internal/config"
	httpServer "simple-file-server/internal/http-server"
	"simple-file-server/internal/utils/logger"
)

func main() {
	cfg := config.MustLoad()
	log := logger.SetupLogger(cfg.Env)

	log.Info("starting file server")
	log.Debug("debug messages are enabled")

	srv := httpServer.New(log, cfg.HTTPServer)
	srv.Start()
}
