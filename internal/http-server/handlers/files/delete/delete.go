package delete

import (
	"errors"
	"log/slog"
	"net/http"
	"simple-file-server/internal/lib/api/response"
	"simple-file-server/internal/lib/logger/sl"
	"simple-file-server/internal/storage"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

type FileDeleter interface {
	Delete(name string) error
}

func New(log *slog.Logger, deleter FileDeleter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.files.delete"

		log = log.With(
			slog.String(sl.OpLogKey, op),
			slog.String(sl.RequestIdLogKey, middleware.GetReqID(r.Context())),
		)

		filename := chi.URLParam(r, "name")
		if filename == "" {
			render.JSON(w, r, response.BadRequest("Filename not specified"))
			log.Info("missing filename parameter")
			return
		}

		log.Info("got filename from request", slog.String("filename", filename))

		if err := deleter.Delete(filename); err != nil {
			if errors.Is(err, storage.ErrFileNotFound) {
				render.JSON(w, r, response.NotFound("File not found"))
				log.Info("file not found")
				return
			}

			render.JSON(w, r, response.InternalError())
			log.Error("failed to delete file", sl.Err(err))
			return
		}

		render.JSON(w, r, response.OK())
	}
}
