package storage

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type Storage interface {
	SaveQRImage(file multipart.File, header *multipart.FileHeader) (string, error)
	SaveQRBytes(data []byte, extension string) (string, error)
	GetFilePath(filename string) string
	DeleteFile(filename string) error
}

type LocalStorage struct {
	baseDir string
}

func NewLocalStorage(baseDir string) (*LocalStorage, error) {
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage dir: %w", err)
	}
	return &LocalStorage{baseDir: baseDir}, nil
}

func (s *LocalStorage) SaveQRImage(file multipart.File, header *multipart.FileHeader) (string, error) {
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".png"
	}

	filename := fmt.Sprintf("qris_%s%s", uuid.New().String(), ext)
	dstPath := filepath.Join(s.baseDir, filename)

	dst, err := os.Create(dstPath)
	if err != nil {
		return "", fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	return filename, nil
}

func (s *LocalStorage) SaveQRBytes(data []byte, extension string) (string, error) {
	if extension == "" {
		extension = ".png"
	}
	if extension[0] != '.' {
		extension = "." + extension
	}

	filename := fmt.Sprintf("qris_%s%s", uuid.New().String(), extension)
	dstPath := filepath.Join(s.baseDir, filename)

	if err := os.WriteFile(dstPath, data, 0644); err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	return filename, nil
}

func (s *LocalStorage) GetFilePath(filename string) string {
	return filepath.Join(s.baseDir, filepath.Base(filename))
}

func (s *LocalStorage) DeleteFile(filename string) error {
	path := s.GetFilePath(filename)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}
	return os.Remove(path)
}
