package handler

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAnnouncementServeImage(t *testing.T) {
	gin.SetMode(gin.TestMode)

	dataDir := t.TempDir()
	imagesDir := filepath.Join(dataDir, "announcements", "images")
	require.NoError(t, os.MkdirAll(imagesDir, 0755))

	pngBytes := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0x00, 0x00, 0x00, 0x0d}
	filename := "20261227_abcdef1234567890.png"
	require.NoError(t, os.WriteFile(filepath.Join(imagesDir, filename), pngBytes, 0644))

	// File outside images dir to test traversal/symlink rejection
	outsideFile := filepath.Join(dataDir, "secret.png")
	require.NoError(t, os.WriteFile(outsideFile, []byte("secret"), 0644))
	require.NoError(t, os.Symlink(outsideFile, filepath.Join(imagesDir, "symlink_escape.png")))

	h := NewAnnouncementHandler(nil)
	h.SetDataDir(dataDir)

	r := gin.New()
	r.GET("/api/v1/announcements/images/:filename", h.ServeImage)

	t.Run("serves valid image with security headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/announcements/images/"+filename, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, "image/png", rec.Header().Get("Content-Type"))
		require.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
		require.Contains(t, rec.Header().Get("Cache-Control"), "immutable")
		require.Equal(t, pngBytes, rec.Body.Bytes())
	})

	t.Run("rejects missing file", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/announcements/images/nonexistent.png", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("rejects disallowed extension", func(t *testing.T) {
		require.NoError(t, os.WriteFile(filepath.Join(imagesDir, "bad.svg"), []byte("<svg/>"), 0644))
		req := httptest.NewRequest(http.MethodGet, "/api/v1/announcements/images/bad.svg", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("rejects symlink escaping image dir", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/announcements/images/symlink_escape.png", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}
