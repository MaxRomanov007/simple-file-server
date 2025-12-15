package filesystem

import (
	"fmt"
	"os"
	"simple-file-server/internal/storage/filesystem/repositories/files"
)

type Filesystem struct {
	FilesRepository *files.Repository
}

func New(basePath string) (*Filesystem, error) {
	const op = "storage.filesystem.New"

	fileInfo, err := os.Stat(basePath)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to get fileinfo of base path: %w", op, err)
	}
	if !fileInfo.IsDir() {
		return nil, fmt.Errorf("%s: base path is not a directory", op)
	}

	return &Filesystem{
		FilesRepository: files.New(basePath),
	}, nil
}
