package admin

import (
	"strconv"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// GameHandler handles admin endpoints for the integrated Games Hub.
type GameHandler struct {
	svc *service.GameService
}

// NewGameHandler creates a new admin GameHandler.
func NewGameHandler(svc *service.GameService) *GameHandler {
	return &GameHandler{svc: svc}
}

func (h *GameHandler) adminUserID(c *gin.Context) (int64, bool) {
	sub, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || sub.UserID <= 0 {
		response.Unauthorized(c, "请先登录管理员账号。")
		return 0, false
	}
	return sub.UserID, true
}

func (h *GameHandler) EngineStatus(c *gin.Context) {
	response.Success(c, h.svc.EngineStatus(c.Request.Context()))
}

func (h *GameHandler) Prizes(c *gin.Context) {
	adminID, ok := h.adminUserID(c)
	if !ok {
		return
	}
	data, err := h.svc.PrizeCatalog(c.Request.Context(), &adminID, true)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}

func (h *GameHandler) SavePrize(c *gin.Context) {
	var input service.GamePrizeSaveInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请求参数无效。")
		return
	}
	data, err := h.svc.SavePrizeWithCodes(c.Request.Context(), input)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}

func (h *GameHandler) Orders(c *gin.Context) {
	var before *int64
	if raw := strings.TrimSpace(c.Query("before")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			response.BadRequest(c, "分页参数无效。")
			return
		}
		before = &v
	}
	data, err := h.svc.RewardOrders(c.Request.Context(), nil, before)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}

func (h *GameHandler) FulfillOrder(c *gin.Context) {
	var input service.GameFulfillInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请求参数无效。")
		return
	}
	data, err := h.svc.FulfillReward(c.Request.Context(), input.ID)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}

func (h *GameHandler) PointRules(c *gin.Context) {
	data, err := h.svc.GamePointRules(c.Request.Context())
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}

func (h *GameHandler) SavePointRule(c *gin.Context) {
	var input service.GamePointRuleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请求参数无效。")
		return
	}
	data, err := h.svc.SaveGamePointRule(c.Request.Context(), input)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}

func (h *GameHandler) PointUsers(c *gin.Context) {
	var after *int64
	if raw := strings.TrimSpace(c.Query("after")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			response.BadRequest(c, "分页参数无效。")
			return
		}
		after = &v
	}
	data, err := h.svc.PointUsers(c.Request.Context(), c.Query("search"), after)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}

func (h *GameHandler) PointAdjustments(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || userID <= 0 {
		response.BadRequest(c, "用户 ID 无效。")
		return
	}
	data, err := h.svc.PointAdjustments(c.Request.Context(), userID)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}

func (h *GameHandler) AdjustPoints(c *gin.Context) {
	adminID, ok := h.adminUserID(c)
	if !ok {
		return
	}
	userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || userID <= 0 {
		response.BadRequest(c, "用户 ID 无效。")
		return
	}
	var input service.GamePointAdjustInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请求参数无效。")
		return
	}
	data, err := h.svc.AdjustPoints(c.Request.Context(), userID, adminID, input)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}

func (h *GameHandler) ScoreReviews(c *gin.Context) {
	data, err := h.svc.ScoreReviews(c.Request.Context())
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}

func (h *GameHandler) ReviewScore(c *gin.Context) {
	adminID, ok := h.adminUserID(c)
	if !ok {
		return
	}
	var input service.GameScoreReviewInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请求参数无效。")
		return
	}
	data, err := h.svc.ReviewScore(c.Request.Context(), adminID, input)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, data)
}
