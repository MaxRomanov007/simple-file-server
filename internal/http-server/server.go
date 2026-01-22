package httpServer

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"simple-file-server/internal/config"
	delete2 "simple-file-server/internal/http-server/handlers/files/delete"
	"simple-file-server/internal/http-server/handlers/files/save"
	mwLogger "simple-file-server/internal/http-server/middlewares/logger"
	"simple-file-server/internal/lib/logger/sl"
	"simple-file-server/internal/storage/filesystem"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

type Server struct {
	log *slog.Logger
	srv *http.Server
}

func New(log *slog.Logger, cfg *config.Config) (*Server, error) {
	const op = "http-server.New"

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(mwLogger.New(log))
	router.Use(middleware.Recoverer)

	router.Use(cors.Handler(cors.Options{
		// AllowedOrigins:   []string{"https://foo.com"}, // Use this to allow specific origin hosts
		AllowedOrigins: []string{"https://*", "http://*"},
		// AllowOriginFunc:  func(r *http.Request, origin string) bool { return true },
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))

	storage, err := filesystem.New(cfg.Files.BasePath)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to create filesystem: %w", op, err)
	}

	router.Route("/files", func(r chi.Router) {
		r.Use(middleware.BasicAuth("file-server", map[string]string{
			cfg.HTTPServer.Login: cfg.HTTPServer.Password,
		}))

		r.Post("/", save.New(log, cfg.Files, storage.FilesRepository))
		r.Delete("/{name}", delete2.New(log, storage.FilesRepository))
	})

	fs := http.FileServer(http.Dir(cfg.Files.BasePath))
	router.Handle("/*", http.StripPrefix("/", fs))

	srv := &http.Server{
		Addr:         cfg.Address,
		Handler:      router,
		ReadTimeout:  cfg.Timeout,
		WriteTimeout: cfg.Timeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	return &Server{log, srv}, nil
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
