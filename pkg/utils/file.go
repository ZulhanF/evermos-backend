package utils

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// UploadFile handles file upload
func UploadFile(file multipart.File, fileHeader *multipart.FileHeader, uploadPath string) (string, error) {
	// Create upload directory if not exists
	if err := os.MkdirAll(uploadPath, os.ModePerm); err != nil {
		return "", err
	}

	// Generate unique filename
	timestamp := time.Now().Unix()
	ext := filepath.Ext(fileHeader.Filename)
	originalName := strings.TrimSuffix(fileHeader.Filename, ext)
	filename := fmt.Sprintf("%d-%s%s", timestamp, originalName, ext)
	
	// Create destination file
	dst, err := os.Create(filepath.Join(uploadPath, filename))
	if err != nil {
		return "", err
	}
	defer dst.Close()

	// Copy file
	if _, err := io.Copy(dst, file); err != nil {
		return "", err
	}

	return filename, nil
}

// DeleteFile deletes a file from the filesystem
func DeleteFile(filePath string) error {
	if filePath == "" {
		return nil
	}
	
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil
	}
	
	return os.Remove(filePath)
}
