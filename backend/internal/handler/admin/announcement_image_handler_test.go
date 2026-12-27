package admin

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func buildMultipartImageRequest(t *testing.T, fieldName, filename string, payload []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(fieldName, filename)
	require.NoError(t, err)
	_, err = part.Write(payload)
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/announcements/images", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func TestAnnouncementUploadImage_ValidFormats(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Minimal magic headers recognized by http.DetectContentType
	cases := []struct {
		name        string
		filename    string
		payload     []byte
		wantExt     string
		wantMime    string
	}{
		{
			name:     "png",
			filename: "screenshot.png",
			payload:  []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0x00, 0x00, 0x00, 0x0d, 'I', 'H', 'D', 'R'},
			wantExt:  ".png",
			wantMime: "image/png",
		},
		{
			name:     "jpeg",
			filename: "photo.jpg",
			payload:  []byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 'J', 'F', 'I', 'F'},
			wantExt:  ".jpg",
			wantMime: "image/jpeg",
		},
		{
			name:     "gif",
			filename: "anim.gif",
			payload:  []byte("GIF89a\x01\x00\x01\x00\x80\x00\x00"),
			wantExt:  ".gif",
			wantMime: "image/gif",
		},
		{
			name:     "webp",
			filename: "banner.webp",
			payload:  []byte{'R', 'I', 'F', 'F', 0x24, 0x00, 0x00, 0x00, 'W', 'E', 'B', 'P', 'V', 'P', '8', ' '},
			wantExt:  ".webp",
			wantMime: "image/webp",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dataDir := t.TempDir()
			h := NewAnnouncementHandler(nil)
			h.SetDataDir(dataDir)

			r := gin.New()
			r.POST("/api/v1/admin/announcements/images", h.UploadImage)

			req := buildMultipartImageRequest(t, "file", tc.filename, tc.payload)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

			var resp struct {
				Code int `json:"code"`
				Data struct {
					URL         string `json:"url"`
					Filename    string `json:"filename"`
					ContentType string `json:"content_type"`
					Size        int    `json:"size"`
				} `json:"data"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
			require.Equal(t, 0, resp.Code)
			require.Equal(t, tc.wantMime, resp.Data.ContentType)
			require.Equal(t, len(tc.payload), resp.Data.Size)
			require.True(t, strings.HasSuffix(resp.Data.Filename, tc.wantExt))
			require.Equal(t, "/api/v1/announcements/images/"+resp.Data.Filename, resp.Data.URL)

			saved, err := os.ReadFile(filepath.Join(dataDir, "announcements", "images", resp.Data.Filename))
			require.NoError(t, err)
			require.Equal(t, tc.payload, saved)
		})
	}
}

func TestAnnouncementUploadImage_RejectsInvalidAndOversizedFiles(t *testing.T) {
	gin.SetMode(gin.TestMode)

	dataDir := t.TempDir()
	h := NewAnnouncementHandler(nil)
	h.SetDataDir(dataDir)

	r := gin.New()
	r.POST("/api/v1/admin/announcements/images", h.UploadImage)

	t.Run("rejects svg", func(t *testing.T) {
		req := buildMultipartImageRequest(t, "file", "xss.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("rejects plain text", func(t *testing.T) {
		req := buildMultipartImageRequest(t, "file", "fake.png", []byte("not an image at all"))
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("rejects empty file", func(t *testing.T) {
		req := buildMultipartImageRequest(t, "file", "empty.png", []byte{})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("rejects file over 5MB", func(t *testing.T) {
		oversized := make([]byte, maxAnnouncementImageBytes+16)
		copy(oversized, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
		req := buildMultipartImageRequest(t, "file", "huge.png", oversized)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		require.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
	})
}
