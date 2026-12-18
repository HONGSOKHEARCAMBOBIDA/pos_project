package utils

import (
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

var allowedImageExt = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true}

const MaxImageSize = 5 << 20 // 5MB

// SaveImage saves the file under baseDir/subDir and returns the relative path.
func SaveImage(fh *multipart.FileHeader, baseDir, subDir string, save func(*multipart.FileHeader, string) error) (string, error) {
	if fh.Size > MaxImageSize {
		return "", fmt.Errorf("image too large (max 5MB)")
	}
	ext := strings.ToLower(filepath.Ext(fh.Filename))
	if !allowedImageExt[ext] {
		return "", fmt.Errorf("unsupported image type")
	}

	relDir := filepath.Join(subDir, time.Now().Format("2006/01"))
	if err := os.MkdirAll(filepath.Join(baseDir, relDir), 0o755); err != nil {
		return "", err
	}

	rel := filepath.ToSlash(filepath.Join(relDir, uuid.NewString()+ext))
	if err := save(fh, filepath.Join(baseDir, rel)); err != nil {
		return "", err
	}
	return rel, nil
}

const StorageDir = "./storage"

func RemoveImage(rel string) {
	if rel == "" {
		return
	}
	_ = os.Remove(filepath.Join(StorageDir, rel))
}
