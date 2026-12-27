package admin

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

const (
	maxAnnouncementImageBytes       int64 = 5 << 20 // 5 MiB
	maxAnnouncementImageUploadBytes int64 = maxAnnouncementImageBytes + (512 << 10)
	defaultAnnouncementDataDir            = "./data"
)

func (h *AnnouncementHandler) announcementImagesDir() string {
	base := strings.TrimSpace(h.dataDir)
	if base == "" {
		base = defaultAnnouncementDataDir
	}
	return filepath.Join(base, "announcements", "images")
}

func detectAnnouncementImageType(data []byte) (contentType string, ext string, ok bool) {
	detected := http.DetectContentType(data)
	switch detected {
	case "image/png":
		return "image/png", ".png", true
	case "image/jpeg":
		return "image/jpeg", ".jpg", true
	case "image/gif":
		return "image/gif", ".gif", true
	case "image/webp":
		return "image/webp", ".webp", true
	default:
		return "", "", false
	}
}

func generateAnnouncementImageFilename(ext string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s_%s%s", time.Now().UTC().Format("20060102"), hex.EncodeToString(buf), ext), nil
}

// UploadImage handles uploading an image for announcement content.
// POST /api/v1/admin/announcements/images
func (h *AnnouncementHandler) UploadImage(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAnnouncementImageUploadBytes)

	file, _, err := c.Request.FormFile("file")
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			response.Error(c, http.StatusRequestEntityTooLarge, "Image size exceeds 5MB limit")
			return
		}
		response.BadRequest(c, "Image file is required")
		return
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(io.LimitReader(file, maxAnnouncementImageBytes+1))
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			response.Error(c, http.StatusRequestEntityTooLarge, "Image size exceeds 5MB limit")
			return
		}
		response.BadRequest(c, "Failed to read image file")
		return
	}
	if len(data) == 0 {
		response.BadRequest(c, "Image file is empty")
		return
	}
	if int64(len(data)) > maxAnnouncementImageBytes {
		response.Error(c, http.StatusRequestEntityTooLarge, "Image size exceeds 5MB limit")
		return
	}

	contentType, ext, ok := detectAnnouncementImageType(data)
	if !ok {
		response.BadRequest(c, "Only PNG, JPEG, GIF, and WebP images are supported")
		return
	}

	imagesDir := h.announcementImagesDir()
	if err := os.MkdirAll(imagesDir, 0755); err != nil {
		response.InternalError(c, "Failed to prepare image storage directory")
		return
	}

	filename, err := generateAnnouncementImageFilename(ext)
	if err != nil {
		response.InternalError(c, "Failed to generate image filename")
		return
	}

	tmpFile, err := os.CreateTemp(imagesDir, ".upload-*")
	if err != nil {
		response.InternalError(c, "Failed to save image file")
		return
	}
	tmpPath := tmpFile.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		response.InternalError(c, "Failed to write image file")
		return
	}
	if err := tmpFile.Chmod(0644); err != nil {
		_ = tmpFile.Close()
		response.InternalError(c, "Failed to set image file permissions")
		return
	}
	if err := tmpFile.Close(); err != nil {
		response.InternalError(c, "Failed to finalize image file")
		return
	}

	targetPath := filepath.Join(imagesDir, filename)
	if err := os.Rename(tmpPath, targetPath); err != nil {
		response.InternalError(c, "Failed to store image file")
		return
	}
	cleanupTmp = false

	response.Success(c, gin.H{
		"url":          "/api/v1/announcements/images/" + filename,
		"filename":     filename,
		"content_type": contentType,
		"size":         len(data),
	})
}
