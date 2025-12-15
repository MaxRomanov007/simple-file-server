package httpServer

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"simple-file-server/internal/config"
	mwLogger "simple-file-server/internal/http-server/middlewares/logger"
	"simple-file-server/internal/lib/logger/sl"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Server struct {
	log *slog.Logger
	srv *http.Server
}

func New(log *slog.Logger, cfg config.HTTPServer) *Server {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(mwLogger.New(log))
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)

	srv := &http.Server{
		Addr:         cfg.Address,
		Handler:      router,
		ReadTimeout:  cfg.Timeout,
		WriteTimeout: cfg.Timeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	return &Server{log, srv}
}

func (s *Server) Start() {
	s.log.Info("starting server", slog.String("address", s.srv.Addr))

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		s.log.Info("shutting down server")

		shutdownCtx, shutdownRelease := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownRelease()

		if err := s.srv.Shutdown(shutdownCtx); err != nil {
			s.log.Error("failed to shut down server", sl.Err(err))
		}
	}()

	if err := s.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		s.log.Error("failed to start server", sl.Err(err))
	}

	s.log.Info("server stopped")
}
