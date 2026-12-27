package handler

import (
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// IQTestHandler exposes both public scheduled IQ test results and
// authenticated user live IQ test lab endpoints.
type IQTestHandler struct {
	svc *service.GroupMonitorService
}

// NewIQTestHandler creates a new IQTestHandler backed by GroupMonitorService.
func NewIQTestHandler(svc *service.GroupMonitorService) *IQTestHandler {
	return &IQTestHandler{svc: svc}
}

// GetQuestions returns the curated question catalog for the Live IQ Test Lab.
// GET /api/v1/iq-tests/questions
func (h *IQTestHandler) GetQuestions(c *gin.Context) {
	if h.svc == nil {
		response.NotFound(c, "IQ test service is not available")
		return
	}
	response.Success(c, gin.H{
		"questions": h.svc.IQTestQuestions(),
	})
}

// GetScheduled returns aggregated public scheduled IQ test results across active public groups.
// GET /api/v1/iq-tests/scheduled?days=1
func (h *IQTestHandler) GetScheduled(c *gin.Context) {
	if h.svc == nil {
		response.NotFound(c, "IQ test service is not available")
		return
	}
	days := 1
	if raw := strings.TrimSpace(c.Query("days")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && (parsed == 1 || parsed == 7 || parsed == 30) {
			days = parsed
		}
	}
	res, err := h.svc.GetScheduledIQTests(c.Request.Context(), days)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}

// ListMyKeys returns active API keys belonging to the logged-in user (masked).
// GET /api/v1/iq-tests/my-keys
func (h *IQTestHandler) ListMyKeys(c *gin.Context) {
	if h.svc == nil {
		response.NotFound(c, "IQ test service is not available")
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}
	keys, err := h.svc.ListUserIQTestKeys(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"keys": keys})
}

// ListKeyModels discovers live models available for one of the user's own API keys.
// GET /api/v1/iq-tests/keys/:id/models
func (h *IQTestHandler) ListKeyModels(c *gin.Context) {
	if h.svc == nil {
		response.NotFound(c, "IQ test service is not available")
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}
	keyID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || keyID <= 0 {
		response.BadRequest(c, "Invalid API key ID")
		return
	}
	models, err := h.svc.DiscoverModelsForUserKey(c.Request.Context(), subject.UserID, keyID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"models": models})
}

// RunTest executes a live IQ test using the user's own API key.
// POST /api/v1/iq-tests/run
func (h *IQTestHandler) RunTest(c *gin.Context) {
	if h.svc == nil {
		response.NotFound(c, "IQ test service is not available")
		return
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}
	var req service.IQTestRunRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body: "+err.Error())
		return
	}
	res, err := h.svc.RunLiveIQTest(c.Request.Context(), subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}
