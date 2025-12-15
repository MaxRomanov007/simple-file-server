package files

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
)

func IsAllowed(file multipart.File, allowedTypes []string) (bool, error) {
	const op = "utils.files.IsAllowed"

	if len(allowedTypes) == 0 {
		return true, nil
	}

	buf := make([]byte, 512)
	if _, err := file.Read(buf); err != nil {
		if errors.Is(err, io.EOF) {
			return false, nil
		}

		return false, fmt.Errorf("%s: failed to read from file: %w", op, err)
	}

	if _, err := file.Seek(0, 0); err != nil {
		return false, fmt.Errorf("%s: failed to seek to start of file: %w", op, err)
	}

	contentType := http.DetectContentType(buf)
	for _, allowedType := range allowedTypes {
		if strings.HasPrefix(contentType, allowedType) {
			return true, nil
		}
	}

	return false, nil
}
