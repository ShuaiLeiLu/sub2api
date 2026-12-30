package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// WeChatBotBindHandler handles both user-web and bot-admin WeChat account binding endpoints.
type WeChatBotBindHandler struct {
	svc *service.WeChatBotBindService
}

// NewWeChatBotBindHandler constructs a WeChatBotBindHandler.
func NewWeChatBotBindHandler(svc *service.WeChatBotBindService) *WeChatBotBindHandler {
	return &WeChatBotBindHandler{svc: svc}
}

// CreateBindCodeRequest is sent by the WeChat bot to generate a short-lived binding code.
type CreateBindCodeRequest struct {
	WxID       string `json:"wxid" binding:"required"`
	WeChatName string `json:"wechat_name"`
}

// ConfirmBindCodeRequest is sent by the logged-in web user to confirm a binding code.
type ConfirmBindCodeRequest struct {
	Code string `json:"code" binding:"required"`
}

// BotRedeemRequest is sent by the WeChat bot to redeem a card code for a bound user.
type BotRedeemRequest struct {
	Code string `json:"code" binding:"required"`
}

// GetMyBinding GET /api/v1/user/wechat-bot/binding
func (h *WeChatBotBindHandler) GetMyBinding(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	status, err := h.svc.GetUserBindingStatus(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, status)
}

// UnbindMe DELETE /api/v1/user/wechat-bot/binding
func (h *WeChatBotBindHandler) UnbindMe(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	removed, err := h.svc.UnbindByUserID(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"unbound": removed})
}

// PreviewBind GET /api/v1/user/wechat-bot/bind-preview?code=XXXX
func (h *WeChatBotBindHandler) PreviewBind(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	preview, err := h.svc.PreviewBindCode(c.Request.Context(), subject.UserID, c.Query("code"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, preview)
}

// ConfirmBind POST /api/v1/user/wechat-bot/bind-confirm
func (h *WeChatBotBindHandler) ConfirmBind(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req ConfirmBindCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	status, err := h.svc.ConfirmBindCode(c.Request.Context(), subject.UserID, req.Code)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, status)
}

// CreateBindCode POST /api/v1/admin/wechat-bot/bind-code
func (h *WeChatBotBindHandler) CreateBindCode(c *gin.Context) {
	var req CreateBindCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	result, err := h.svc.CreateBindCode(c.Request.Context(), req.WxID, req.WeChatName)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

// GetAccountSummary GET /api/v1/admin/wechat-bot/bindings/:wxid/summary
func (h *WeChatBotBindHandler) GetAccountSummary(c *gin.Context) {
	summary, err := h.svc.GetAccountSummaryByWxID(c.Request.Context(), c.Param("wxid"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, summary)
}

// ListAPIKeys GET /api/v1/admin/wechat-bot/bindings/:wxid/keys
func (h *WeChatBotBindHandler) ListAPIKeys(c *gin.Context) {
	keys, err := h.svc.ListAPIKeysByWxID(c.Request.Context(), c.Param("wxid"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"keys": keys})
}

// Redeem POST /api/v1/admin/wechat-bot/bindings/:wxid/redeem
func (h *WeChatBotBindHandler) Redeem(c *gin.Context) {
	var req BotRedeemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	res, err := h.svc.RedeemByWxID(c.Request.Context(), c.Param("wxid"), req.Code)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{
		"redeem":      dto.RedeemCodeFromService(res.Code).Localized(c.GetHeader("Accept-Language")),
		"new_balance": res.NewBalance,
	})
}

// UnbindByWxID DELETE /api/v1/admin/wechat-bot/bindings/:wxid
func (h *WeChatBotBindHandler) UnbindByWxID(c *gin.Context) {
	removed, err := h.svc.UnbindByWxID(c.Request.Context(), c.Param("wxid"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"unbound": removed})
}
