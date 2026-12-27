//go:build unit

package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type gamesBackendModeSettingRepo struct {
	service.SettingRepository
	backendMode bool
}

func (r *gamesBackendModeSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	if key == service.SettingKeyBackendModeEnabled {
		if r.backendMode {
			return "true", nil
		}
		return "false", nil
	}
	return "", service.ErrSettingNotFound
}

func TestRegisterGameRoutes_BackendModeAllowsAdminAfterOptionalJWT(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Fake internal Rust game engine responding to /internal/session and /internal/events.
	engine := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/internal/session":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"token":"player-tok-1"}`))
		case "/internal/events":
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("data: {}\n\n"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer engine.Close()

	t.Setenv("GAMES_ENGINE_URL", engine.URL)
	runner := service.NewGameEngineRunner(nil)
	gameSvc := service.NewGameService(nil, nil, runner)
	gameHandler := handler.NewGameHandler(gameSvc)

	settings := service.NewSettingService(&gamesBackendModeSettingRepo{backendMode: true}, nil)

	fakeOptionalJWT := middleware.OptionalJWTAuthMiddleware(func(c *gin.Context) {
		switch c.GetHeader("Authorization") {
		case "Bearer admin-jwt":
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 1})
			c.Set(string(middleware.ContextKeyUserRole), "admin")
		case "Bearer user-jwt":
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 2})
			c.Set(string(middleware.ContextKeyUserRole), "user")
		}
		c.Next()
	})
	fakeJWT := middleware.JWTAuthMiddleware(func(c *gin.Context) {
		if c.GetHeader("Authorization") == "" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		fakeOptionalJWT(c)
	})

	r := gin.New()
	RegisterGameRoutes(
		r.Group("/api/v1"),
		&handler.Handlers{Games: gameHandler},
		fakeJWT,
		fakeOptionalJWT,
		settings,
		nil,
	)
	ts := httptest.NewServer(r)
	defer ts.Close()

	t.Run("admin can create game session in backend mode", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/games/session", http.NoBody)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer admin-jwt")
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()
		require.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("events SSE stream with player token is not blocked by BackendModeUserGuard", func(t *testing.T) {
		resp, err := http.Get(ts.URL + "/api/v1/games/events?token=player-tok-1")
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()
		require.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("regular user is blocked in backend mode", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/games/session", http.NoBody)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer user-jwt")
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()
		require.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("anonymous user is blocked in backend mode", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/games/session", http.NoBody)
		require.NoError(t, err)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()
		require.Equal(t, http.StatusForbidden, resp.StatusCode)
	})
}
