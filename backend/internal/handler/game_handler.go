package handler

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httputil"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	gameEngineSecretHeader  = "X-Game-Internal-Secret"
	gameEngineProfileHeader = "X-Game-User-Profile"
	gamePlayerTokenHeader   = "X-Game-Player-Token"
)

// GameHandler serves user-facing and real-time endpoints for the integrated Games Hub.
type GameHandler struct {
	svc *service.GameService
}

// NewGameHandler creates a new GameHandler.
func NewGameHandler(svc *service.GameService) *GameHandler {
	return &GameHandler{svc: svc}
}

func (h *GameHandler) optionalUserID(c *gin.Context) *int64 {
	if sub, ok := middleware.GetAuthSubjectFromContext(c); ok && sub.UserID > 0 {
		id := sub.UserID
		return &id
	}
	return nil
}

func (h *GameHandler) requireUserID(c *gin.Context) (int64, bool) {
	sub, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || sub.UserID <= 0 {
		response.Unauthorized(c, "请先登录智算账号。")
		return 0, false
	}
	return sub.UserID, true
}

// Leaderboard returns today's combined game leaderboard and the caller's own standing.
func (h *GameHandler) Leaderboard(c *gin.Context) {
	data, err := h.svc.DailyLeaderboard(c.Request.Context(), h.optionalUserID(c))
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}

// History lists recent matches with optional filters (game, room, day, before).
func (h *GameHandler) History(c *gin.Context) {
	data, err := h.svc.ListHistory(
		c.Request.Context(),
		strings.TrimSpace(c.Query("game")),
		strings.TrimSpace(c.Query("room")),
		strings.TrimSpace(c.Query("day")),
		strings.TrimSpace(c.Query("before")),
	)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}

// HistoryDetail returns full event replay for a single match.
func (h *GameHandler) HistoryDetail(c *gin.Context) {
	data, err := h.svc.HistoryDetail(c.Request.Context(), strings.TrimSpace(c.Param("id")))
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}

// PointRules returns current win-point configuration per game.
func (h *GameHandler) PointRules(c *gin.Context) {
	data, err := h.svc.GamePointRules(c.Request.Context())
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}

// RewardsCatalog returns active prizes and the logged-in user's point balance.
func (h *GameHandler) RewardsCatalog(c *gin.Context) {
	data, err := h.svc.PrizeCatalog(c.Request.Context(), h.optionalUserID(c), false)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}

// RewardOrders returns the logged-in user's paginated redemption history (including voucher codes).
func (h *GameHandler) RewardOrders(c *gin.Context) {
	userID, ok := h.requireUserID(c)
	if !ok {
		return
	}
	var before *int64
	if raw := strings.TrimSpace(c.Query("before")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			response.BadRequest(c, "分页参数无效。")
			return
		}
		before = &v
	}
	data, err := h.svc.RewardOrders(c.Request.Context(), &userID, before)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}

// RedeemPrize redeems a prize using the logged-in user's points.
func (h *GameHandler) RedeemPrize(c *gin.Context) {
	userID, ok := h.requireUserID(c)
	if !ok {
		return
	}
	var input service.GameRedeemInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请求参数无效。")
		return
	}
	data, err := h.svc.RedeemPrize(c.Request.Context(), userID, input)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}

// Session proxies POST /api/v1/games/session to the internal Rust engine with verified Sub2API user identity.
func (h *GameHandler) Session(c *gin.Context) {
	h.proxyToEngine(c, "/internal/session", false)
}

// Action proxies POST /api/v1/games/action to the internal Rust engine.
func (h *GameHandler) Action(c *gin.Context) {
	h.proxyToEngine(c, "/internal/action", false)
}

// Events proxies GET /api/v1/games/events (SSE stream) to the internal Rust engine.
func (h *GameHandler) Events(c *gin.Context) {
	rc := http.NewResponseController(c.Writer)
	_ = rc.SetWriteDeadline(time.Time{})
	h.proxyToEngine(c, "/internal/events", true)
}

func (h *GameHandler) proxyToEngine(c *gin.Context, enginePath string, streaming bool) {
	target := h.svc.EngineURL()
	if target == nil {
		response.Error(c, http.StatusServiceUnavailable, "对局引擎暂不可用，请稍后重试。")
		return
	}

	var encodedProfile string
	if uid := h.optionalUserID(c); uid != nil {
		if profile, err := h.svc.ResolveUserProfile(c.Request.Context(), *uid); err == nil && profile != nil {
			if raw, err := json.Marshal(struct {
				ID       int64  `json:"id"`
				Username string `json:"username"`
				Avatar   string `json:"avatar"`
				Admin    bool   `json:"admin"`
			}{
				ID:       profile.ID,
				Username: profile.Username,
				Avatar:   profile.Avatar,
				Admin:    profile.Admin,
			}); err == nil {
				encodedProfile = base64.StdEncoding.EncodeToString(raw)
			}
		}
	}

	playerToken := strings.TrimSpace(c.GetHeader(gamePlayerTokenHeader))

	proxy := &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.URL.Path = enginePath
			req.URL.RawPath = ""
			req.Host = target.Host

			// Strip any client-supplied internal headers before injecting verified ones.
			req.Header.Del(gameEngineSecretHeader)
			req.Header.Del(gameEngineProfileHeader)
			req.Header.Del(gamePlayerTokenHeader)
			req.Header.Del("Authorization")

			req.Header.Set(gameEngineSecretHeader, h.svc.InternalSecret())
			if encodedProfile != "" {
				req.Header.Set(gameEngineProfileHeader, encodedProfile)
			}
			if playerToken != "" {
				req.Header.Set("Authorization", "Bearer "+playerToken)
			}
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			if streaming {
				w.Header().Set("Cache-Control", "no-cache, no-store")
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"对局引擎正在启动或暂时不可用，请稍后重试。"}`))
		},
	}

	if streaming {
		proxy.FlushInterval = -1
		proxy.ModifyResponse = func(resp *http.Response) error {
			resp.Header.Set("Cache-Control", "no-cache, no-transform")
			resp.Header.Set("X-Accel-Buffering", "no")
			return nil
		}
	}

	proxy.ServeHTTP(c.Writer, c.Request)
}
