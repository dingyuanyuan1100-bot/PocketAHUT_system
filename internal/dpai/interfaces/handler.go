package interfaces

import (
	"net/http"
	"strconv"

	dpaiApp "github.com/domye/campus/internal/dpai/application"
	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// sseBufferSize 透传读缓冲；栈上数组，避免每次请求在热点路径上分配。
const sseBufferSize = 4096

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

// ChatRequest 发送消息请求。
type ChatRequest struct {
	Message string `json:"message" binding:"required"` // 用户消息
}

// Chat godoc
// @Summary 与安工小智对话（SSE 流式）
// @Description 转发用户消息，原样透传上游 SSE 流（`data: {...}` 分块，`is_end` 表示结束）。
// @Tags 安工小智
// @Security BearerAuth
// @Accept json
// @Produce text/event-stream
// @Param request body ChatRequest true "消息"
// @Success 200 {string} string "SSE 流"
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未登录"
// @Failure 502 {object} response.Response "上游不可用"
// @Router /dpai/chat [post]
func (h *Handler) Chat(c *gin.Context) {
	userID, ok := middleware.MustGetUserIDInt(c)
	if !ok {
		return
	}
	var req ChatRequest
	if !httputil.BindJSON(c, &req) {
		return
	}

	stream, appErr := h.svc.SendMessage(c.Request.Context(), userID, req.Message)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	defer stream.Close()

	prepareSSE(c)
	// 固定栈缓冲：逐块转发并立即 flush，保证前端逐字输出而非等整段完成。
	var buf [sseBufferSize]byte
	for {
		n, err := stream.Read(buf[:])
		if n > 0 {
			if _, writeErr := c.Writer.Write(buf[:n]); writeErr != nil {
				return
			}
			c.Writer.Flush()
		}
		if err != nil {
			return
		}
	}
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
