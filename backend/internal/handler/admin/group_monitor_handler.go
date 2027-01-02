package admin

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// GroupMonitorHandler handles admin endpoints for group degradation checks,
// exact Model Plaza sync, and WeChatPadPro push notifications.
type GroupMonitorHandler struct {
	svc       *service.GroupMonitorService
	adminPush *service.AdminWeChatPushService
}

// NewGroupMonitorHandler creates a new admin GroupMonitorHandler.
func NewGroupMonitorHandler(svc *service.GroupMonitorService, adminPush *service.AdminWeChatPushService) *GroupMonitorHandler {
	return &GroupMonitorHandler{svc: svc, adminPush: adminPush}
}

func (h *GroupMonitorHandler) State(c *gin.Context) {
	var f service.GroupMonitorFilter
	if raw := c.Query("days"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			response.BadRequest(c, "统计范围无效")
			return
		}
		f.Days = v
	}
	if raw := c.Query("group"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			response.BadRequest(c, "分组 ID 无效")
			return
		}
		f.Group = &v
	}
	f.Status = c.Query("status")
	if raw := c.Query("page"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			response.BadRequest(c, "页码无效")
			return
		}
		f.Page = v
	}
	state, err := h.svc.GetState(c.Request.Context(), f)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, state)
}

func (h *GroupMonitorHandler) ProvisionKeys(c *gin.Context) {
	res, err := h.svc.ProvisionMissingKeys(c.Request.Context())
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, res)
}

func (h *GroupMonitorHandler) ConfigureGroup(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "分组 ID 无效")
		return
	}
	var input service.GroupMonitorOptionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请求参数无效")
		return
	}
	if response.ErrorFrom(c, h.svc.ConfigureGroup(c.Request.Context(), id, input)) {
		return
	}
	response.Success(c, true)
}

func (h *GroupMonitorHandler) GroupModels(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "分组 ID 无效")
		return
	}
	models, err := h.svc.GroupModels(c.Request.Context(), id)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, models)
}

func (h *GroupMonitorHandler) RunGroup(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "分组 ID 无效")
		return
	}
	if response.ErrorFrom(c, h.svc.RunGroup(c.Request.Context(), id)) {
		return
	}
	response.Success(c, true)
}

func (h *GroupMonitorHandler) RunBatch(c *gin.Context) {
	var body struct {
		IDs []int64 `json:"ids"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.BadRequest(c, "请求参数无效")
		return
	}
	if response.ErrorFrom(c, h.svc.RunBatch(c.Request.Context(), body.IDs)) {
		return
	}
	response.Success(c, true)
}

func (h *GroupMonitorHandler) PlazaPreview(c *gin.Context) {
	rep, err := h.svc.RunPlazaSync(c.Request.Context(), true, false)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, rep)
}

func (h *GroupMonitorHandler) PlazaSync(c *gin.Context) {
	rep, err := h.svc.RunPlazaSync(c.Request.Context(), false, false)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, rep)
}

func (h *GroupMonitorHandler) SavePlazaSettings(c *gin.Context) {
	var cfg service.GroupMonitorPlazaSettings
	if err := c.ShouldBindJSON(&cfg); err != nil {
		response.BadRequest(c, "请求参数无效")
		return
	}
	if response.ErrorFrom(c, h.svc.SavePlazaSettings(c.Request.Context(), cfg)) {
		return
	}
	response.Success(c, true)
}

func (h *GroupMonitorHandler) ProbeSyncPreview(c *gin.Context) {
	rep, err := h.svc.RunProbeSync(c.Request.Context(), true, false)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, rep)
}

func (h *GroupMonitorHandler) ProbeSyncRun(c *gin.Context) {
	rep, err := h.svc.RunProbeSync(c.Request.Context(), false, false)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, rep)
}

func (h *GroupMonitorHandler) SaveProbeSyncSettings(c *gin.Context) {
	var cfg service.GroupMonitorProbeSyncSettings
	if err := c.ShouldBindJSON(&cfg); err != nil {
		response.BadRequest(c, "请求参数无效")
		return
	}
	if response.ErrorFrom(c, h.svc.SaveProbeSyncSettings(c.Request.Context(), cfg)) {
		return
	}
	response.Success(c, true)
}

func (h *GroupMonitorHandler) SaveWeChat(c *gin.Context) {
	var input service.GroupMonitorWeChatInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请求参数无效")
		return
	}
	if response.ErrorFrom(c, h.svc.SaveWeChat(c.Request.Context(), input)) {
		return
	}
	response.Success(c, true)
}

func (h *GroupMonitorHandler) VerifyWeChat(c *gin.Context) {
	res, err := h.svc.VerifyWeChat(c.Request.Context())
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, res)
}

func (h *GroupMonitorHandler) TestWeChat(c *gin.Context) {
	var snapshot service.GroupMonitorWeChatPublic
	if err := c.ShouldBindJSON(&snapshot); err != nil {
		response.BadRequest(c, "请求参数无效")
		return
	}
	if response.ErrorFrom(c, h.svc.TestWeChat(c.Request.Context(), snapshot)) {
		return
	}
	response.Success(c, true)
}

func (h *GroupMonitorHandler) AdminWeChatPushStatus(c *gin.Context) {
	if h.adminPush == nil {
		response.BadRequest(c, "管理员微信推送服务未初始化")
		return
	}
	status, err := h.adminPush.GetStatus(c.Request.Context())
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, status)
}

func (h *GroupMonitorHandler) SaveAdminWeChatPushSettings(c *gin.Context) {
	if h.adminPush == nil {
		response.BadRequest(c, "管理员微信推送服务未初始化")
		return
	}
	var input service.AdminWeChatPushSettings
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "请求参数无效")
		return
	}
	status, err := h.adminPush.SaveSettings(c.Request.Context(), input)
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, status)
}

func (h *GroupMonitorHandler) TestAdminOrderPush(c *gin.Context) {
	if h.adminPush == nil {
		response.BadRequest(c, "管理员微信推送服务未初始化")
		return
	}
	res, err := h.adminPush.SendTestOrderPush(c.Request.Context())
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, res)
}

func (h *GroupMonitorHandler) SendAdminDailySummary(c *gin.Context) {
	if h.adminPush == nil {
		response.BadRequest(c, "管理员微信推送服务未初始化")
		return
	}
	res, err := h.adminPush.SendDailySummaryNow(c.Request.Context())
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, res)
}
