package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// RegisterGameRoutes registers the built-in Games Hub endpoints under /api/v1/games.
func RegisterGameRoutes(
	v1 *gin.RouterGroup,
	h *handler.Handlers,
	jwtAuth middleware.JWTAuthMiddleware,
	optionalJWT middleware.OptionalJWTAuthMiddleware,
	settingService *service.SettingService,
	panelRateLimiter *middleware.PanelRateLimiter,
) {
	if h.Games == nil {
		return
	}

	games := v1.Group("/games")
	{
		// Real-time SSE stream uses session-issued player_token query param (no global panel rate limit).
		// Note: browser EventSource cannot attach Authorization headers, and player tokens can only be
		// minted via POST /session (which enforces optionalJWT + BackendModeUserGuard).
		games.GET("/events", h.Games.Events)

		// Optional-auth endpoints (guests can browse, play unranked, or spectate; logged-in users play ranked).
		// BackendModeUserGuard MUST come AFTER optionalJWT so admin role is populated in context.
		opt := games.Group("")
		opt.Use(gin.HandlerFunc(optionalJWT))
		opt.Use(middleware.BackendModeUserGuard(settingService))
		{
			opt.POST("/session", h.Games.Session)
			opt.POST("/action", h.Games.Action)
			opt.GET("/leaderboard", panelRateLimiter.PublicIP(), h.Games.Leaderboard)
			opt.GET("/history", panelRateLimiter.PublicIP(), h.Games.History)
			opt.GET("/history/:id", panelRateLimiter.PublicIP(), h.Games.HistoryDetail)
			opt.GET("/points/rules", panelRateLimiter.PublicIP(), h.Games.PointRules)
			opt.GET("/rewards", panelRateLimiter.PublicIP(), h.Games.RewardsCatalog)
		}

		// Authenticated-only endpoints for personal orders & prize redemption.
		authed := games.Group("")
		authed.Use(gin.HandlerFunc(jwtAuth))
		authed.Use(middleware.BackendModeUserGuard(settingService))
		authed.Use(panelRateLimiter.Global())
		{
			authed.GET("/rewards/orders", h.Games.RewardOrders)
			authed.POST("/rewards/redeem", h.Games.RedeemPrize)
		}
	}
}
