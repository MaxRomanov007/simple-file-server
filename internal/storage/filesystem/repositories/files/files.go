package files

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"simple-file-server/internal/storage"
	"strings"

	"github.com/google/uuid"
)

type Repository struct {
	basePath string
}

func New(basePath string) *Repository {
	return &Repository{basePath: basePath}
}

func (r *Repository) Save(file multipart.File, originalName string) (string, error) {
	const op = "storage.filesystem.files.save"

	newName := generateFileName(originalName)
	dstPath := filepath.Join(r.basePath, newName)
	dst, err := os.Create(dstPath)
	if err != nil {
		return "", fmt.Errorf("%s: failed to create file %s: %w", op, newName, err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return "", fmt.Errorf("%s: failed to copy file %s to destination %s: %w", op, originalName, newName, err)
	}

	return newName, nil
}

func generateFileName(originalName string) string {
	ext := filepath.Ext(originalName)

	uid := uuid.New().String()
	filename := strings.Replace(uid, "-", "", -1)

	return filename + ext
}

func (r *Repository) Delete(name string) error {
	const op = "storage.filesystem.files.delete"

	dstPath := filepath.Join(r.basePath, name)
	if err := os.Remove(dstPath); err != nil {
		if os.IsNotExist(err) {
			return storage.ErrFileNotFound
		}

		return fmt.Errorf("%s: failed to delete file %s: %w", op, name, err)
	}

	return nil
}
