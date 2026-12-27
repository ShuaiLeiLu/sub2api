package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// RegisterIQTestRoutes registers public scheduled IQ test endpoints and
// authenticated live IQ test lab endpoints under /api/v1/iq-tests.
func RegisterIQTestRoutes(
	v1 *gin.RouterGroup,
	h *handler.Handlers,
	jwtAuth middleware.JWTAuthMiddleware,
	optionalJWT middleware.OptionalJWTAuthMiddleware,
	settingService *service.SettingService,
	panelRateLimiter *middleware.PanelRateLimiter,
) {
	if h.IQTest == nil {
		return
	}

	publicGroup := v1.Group("/iq-tests")
	publicGroup.Use(panelRateLimiter.PublicIP())
	publicGroup.Use(gin.HandlerFunc(optionalJWT))
	publicGroup.Use(middleware.BackendModeUserGuard(settingService))
	{
		publicGroup.GET("/questions", h.IQTest.GetQuestions)
		publicGroup.GET("/scheduled", h.IQTest.GetScheduled)
	}

	authedGroup := v1.Group("/iq-tests")
	authedGroup.Use(gin.HandlerFunc(jwtAuth))
	authedGroup.Use(middleware.BackendModeUserGuard(settingService))
	authedGroup.Use(panelRateLimiter.Global())
	{
		authedGroup.GET("/my-keys", h.IQTest.ListMyKeys)
		authedGroup.GET("/keys/:id/models", h.IQTest.ListKeyModels)
		authedGroup.POST("/run", panelRateLimiter.Heavy(), h.IQTest.RunTest)
	}
}
