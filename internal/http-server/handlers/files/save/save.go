package save

import (
	"log/slog"
	"mime/multipart"
	"net/http"
	"simple-file-server/internal/config"
	"simple-file-server/internal/lib/api/response"
	"simple-file-server/internal/lib/files"
	"simple-file-server/internal/lib/logger/sl"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

type FileSaver interface {
	Save(file multipart.File, originalName string) (newName string, err error)
}

type Response struct {
	response.Response
	FileName string `json:"fileName"`
}

func New(log *slog.Logger, cfg config.Files, saver FileSaver) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.files.save"

		ctx := r.Context()

		log = log.With(
			slog.String(sl.OpLogKey, op),
			slog.String(sl.RequestIdLogKey, middleware.GetReqID(ctx)),
		)

		err := r.ParseMultipartForm(10 << 20)
		if err != nil {
			render.JSON(w, r, response.BadRequest("Failed to parse multipart form"))
			log.Info("failed to parse multipart form", sl.Err(err))
			return
		}

		log.Debug("multipart form parsed")

		file, header, err := r.FormFile(cfg.FormFieldName)
		if err != nil {
			render.JSON(w, r, response.BadRequest("Failed to get file from multipart form"))
			log.Info("failed to get file from multipart form", sl.Err(err))
			return
		}
		defer file.Close()

		log.Info("file from form", slog.Any("file", FileWithoutHeaders{
			Name: header.Filename,
			Size: header.Size,
		}))

		if header.Size > cfg.MaxSize {
			render.JSON(w, r, response.BadRequest("File size too big"))
			log.Info("file size too big")
			return
		}

		isAllowed, err := files.IsAllowed(file, cfg.AllowedTypes)
		if err != nil {
			render.JSON(w, r, response.InternalError())
			log.Error("failed to check if file is allowed", sl.Err(err))
			return
		}
		if !isAllowed {
			render.JSON(w, r, response.BadRequest("File is not allowed"))
			log.Info("file is not allowed")
			return
		}

		log.Debug("saving file")

		newName, err := saver.Save(file, header.Filename)
		if err != nil {
			render.JSON(w, r, response.InternalError())
			log.Error("failed to save file", sl.Err(err))
			return
		}

		log.Info("file saved", slog.String("name", newName))

		responseOK(w, r, newName)
	}
}

func responseOK(w http.ResponseWriter, r *http.Request, fileName string) {
	render.JSON(w, r, Response{
		Response: response.OK(),
		FileName: fileName,
	})
}

type FileWithoutHeaders struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}
