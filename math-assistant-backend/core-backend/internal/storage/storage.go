package storage

import "io"

type Storage interface {
	Save(file io.Reader, filename string) (string, error)
	Get(path string) (io.ReadCloser, error)
	Delete(fileURL string) error
}