package files

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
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

	basePathAbs, err := filepath.Abs(r.basePath)
	if err != nil {
		return "", fmt.Errorf("%s: failed to get absolute base path: %w", op, err)
	}

	dstPath := filepath.Join(basePathAbs, newName)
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
