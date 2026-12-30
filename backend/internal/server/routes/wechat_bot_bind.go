package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// RegisterWeChatBotBindRoutes registers user-facing web confirmation routes and
// bot-facing admin routes for account-level WeChat bot binding.
func RegisterWeChatBotBindRoutes(
	v1 *gin.RouterGroup,
	h *handler.Handlers,
	jwtAuth middleware.JWTAuthMiddleware,
	adminAuth middleware.AdminAuthMiddleware,
	auditLog middleware.AuditLogMiddleware,
	settingService *service.SettingService,
	panelRateLimiter *middleware.PanelRateLimiter,
) {
	if h == nil || h.WeChatBotBind == nil {
		return
	}

	userGroup := v1.Group("/user/wechat-bot")
	userGroup.Use(gin.HandlerFunc(jwtAuth))
	userGroup.Use(middleware.BackendModeUserGuard(settingService))
	if panelRateLimiter != nil {
		userGroup.Use(panelRateLimiter.Global())
	}
	userGroup.Use(gin.HandlerFunc(auditLog))
	{
		userGroup.GET("/binding", h.WeChatBotBind.GetMyBinding)
		userGroup.DELETE("/binding", h.WeChatBotBind.UnbindMe)
		userGroup.GET("/bind-preview", h.WeChatBotBind.PreviewBind)
		userGroup.POST("/bind-confirm", h.WeChatBotBind.ConfirmBind)
	}

	botGroup := v1.Group("/admin/wechat-bot")
	botGroup.Use(gin.HandlerFunc(adminAuth))
	botGroup.Use(gin.HandlerFunc(auditLog))
	{
		botGroup.POST("/bind-code", h.WeChatBotBind.CreateBindCode)
		botGroup.GET("/balances", h.WeChatBotBind.ListBoundBalances)
		botGroup.GET("/bindings/:wxid/summary", h.WeChatBotBind.GetAccountSummary)
		botGroup.GET("/bindings/:wxid/keys", h.WeChatBotBind.ListAPIKeys)
		botGroup.POST("/bindings/:wxid/redeem", h.WeChatBotBind.Redeem)
		botGroup.POST("/bindings/:wxid/recharge", h.WeChatBotBind.Recharge)
		botGroup.DELETE("/bindings/:wxid", h.WeChatBotBind.UnbindByWxID)
	}
}
