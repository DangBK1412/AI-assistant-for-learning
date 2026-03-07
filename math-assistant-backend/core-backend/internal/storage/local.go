package storage

import (
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type LocalStorage struct {
	BasePath string
}

func NewLocalStorage(basePath string) *LocalStorage {
	os.MkdirAll(basePath, os.ModePerm)
	return &LocalStorage{BasePath: basePath}
}

func (localStorage *LocalStorage) Save(file io.Reader, filename string) (string, error) {
	extension := filepath.Ext(filename)
	newName := uuid.New().String() + extension
	fullPath := filepath.Join(localStorage.BasePath, newName)

	out, err := os.Create(fullPath)

	if err != nil {
		return "", err
	}

	defer out.Close()

	_, err = io.Copy(out, file)
	if err != nil {
		return "", err
	}

	return fullPath, nil
}

func (localStorage *LocalStorage) Delete(fileURL string) error {
	return os.Remove(fileURL)
}

func (localStorage *LocalStorage) Get(path string) (io.ReadCloser, error) {
	return os.Open(path)
}