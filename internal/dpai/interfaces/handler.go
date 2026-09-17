package interfaces

import (
	"net/http"
	"strconv"

	dpaiApp "github.com/domye/campus/internal/dpai/application"
	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// Handler 安工小智 HTTP 处理器。
type Handler struct {
	svc *dpaiApp.Service
}

// NewHandler 创建安工小智处理器。
func NewHandler(svc *dpaiApp.Service) *Handler {
	return &Handler{svc: svc}
}

// GetConversation godoc
// @Summary 获取当前用户的安工小智会话
// @Description 返回当前用户的会话 ID（不存在则自动创建）。后续聊天与历史查询都基于该会话。
// @Tags 安工小智
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.Response{data=ConversationResponse}
// @Failure 401 {object} response.Response "未登录"
// @Failure 502 {object} response.Response "上游不可用"
// @Router /dpai/conversation [get]
func (h *Handler) GetConversation(c *gin.Context) {
	userID, ok := middleware.MustGetUserIDInt(c)
	if !ok {
		return
	}
	conversationID, appErr := h.svc.Conversation(c.Request.Context(), userID)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, ConversationResponse{ConversationID: conversationID})
}

// ConversationResponse 会话响应。
type ConversationResponse struct {
	ConversationID string `json:"conversationId"`
}

// GetHistory godoc
// @Summary 查询当前用户的聊天记录
// @Tags 安工小智
// @Security BearerAuth
// @Produce json
// @Param page query int false "页码，从 1 开始"
// @Param size query int false "每页条数，默认 20，上限 50"
// @Success 200 {object} response.Response{data=HistoryResponse}
// @Failure 401 {object} response.Response "未登录"
// @Failure 502 {object} response.Response "上游不可用"
// @Router /dpai/conversation/messages [get]
func (h *Handler) GetHistory(c *gin.Context) {
	userID, ok := middleware.MustGetUserIDInt(c)
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.Query("page"))
	size, _ := strconv.Atoi(c.Query("size"))

	records, appErr := h.svc.History(c.Request.Context(), userID, page, size)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	if records == nil {
		records = []dpaiDomain.ChatRecord{}
	}
	response.Success(c, HistoryResponse{Records: records})
}

// HistoryResponse 历史消息响应。
type HistoryResponse struct {
	Records []dpaiDomain.ChatRecord `json:"records"`
}

// prepareSSE 设置 SSE 响应头并立即提交，确保首块到达时客户端已进入流式读取。
// 不设 Connection：HTTP/1.1 默认 keep-alive，HTTP/2 禁止该头。
func prepareSSE(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream; charset=utf-8")
	c.Header("Cache-Control", "no-cache")
	// 反向代理（nginx）默认缓冲会破坏流式输出。
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)
	c.Writer.Flush()
}
