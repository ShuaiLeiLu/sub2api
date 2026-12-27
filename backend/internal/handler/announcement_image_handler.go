package handler

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

const defaultAnnouncementDataDir = "./data"

var validAnnouncementImageFilename = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,110}\.(png|jpg|jpeg|gif|webp)$`)

func (h *AnnouncementHandler) announcementImagesDir() string {
	base := strings.TrimSpace(h.dataDir)
	if base == "" {
		base = defaultAnnouncementDataDir
	}
	return filepath.Join(base, "announcements", "images")
}

func announcementImageContentType(filename string) string {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	default:
		return "application/octet-stream"
	}
}

// ServeImage serves an uploaded announcement image.
// GET /api/v1/announcements/images/:filename
// No JWT required (browser img tags cannot carry Authorization headers).
func (h *AnnouncementHandler) ServeImage(c *gin.Context) {
	filename := c.Param("filename")
	if !validAnnouncementImageFilename.MatchString(filename) {
		c.Status(http.StatusNotFound)
		return
	}

	imagesDir := filepath.Clean(h.announcementImagesDir())
	targetPath := filepath.Clean(filepath.Join(imagesDir, filename))
	if !isPathWithinBase(targetPath, imagesDir) {
		c.Status(http.StatusNotFound)
		return
	}

	realDir, err := filepath.EvalSymlinks(imagesDir)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	realTarget, err := filepath.EvalSymlinks(targetPath)
	if err != nil || !isPathWithinBase(realTarget, realDir) {
		c.Status(http.StatusNotFound)
		return
	}

	info, err := os.Stat(realTarget)
	if err != nil || !info.Mode().IsRegular() {
		c.Status(http.StatusNotFound)
		return
	}

	f, err := os.Open(realTarget)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	defer func() { _ = f.Close() }()

	c.Header("Content-Type", announcementImageContentType(filename))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeContent(c.Writer, c.Request, filename, info.ModTime(), f)
}
