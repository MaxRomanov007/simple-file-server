package storage

import "errors"

type Error struct {
	Message string
}

func (s *Error) Error() string {
	return s.Message
}

func New(message string) *Error {
	return &Error{Message: message}
}

var (
	ErrFileNotFound = errors.New("file not found")
)
