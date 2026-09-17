package interfaces

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	dpaiApp "github.com/domye/campus/internal/dpai/application"
	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/logger"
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

// NewConversation godoc
// @Summary 开启新对话
// @Description 为当前用户建立一条新会话并返回其 ID；旧会话不再被引用（历史接口此后只返回新会话的消息）。
// @Tags 安工小智
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.Response{data=ConversationResponse}
// @Failure 401 {object} response.Response "未登录"
// @Failure 502 {object} response.Response "上游不可用"
// @Router /dpai/conversation [post]
func (h *Handler) NewConversation(c *gin.Context) {
	userID, ok := middleware.MustGetUserIDInt(c)
	if !ok {
		return
	}
	conversationID, appErr := h.svc.NewConversation(c.Request.Context(), userID)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, ConversationResponse{ConversationID: conversationID})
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

// sseWriteDeadlineWarnOnce 只首次记录「不支持清除写截止」：能力由进程环境决定，
// 每请求重复记录只会刷屏，但不记录又会变成静默降级。
var sseWriteDeadlineWarnOnce sync.Once

// prepareSSE 设置 SSE 响应头、清除本请求的写截止并立即提交，确保首块到达时客户端已进入流式读取。
// 不设 Connection：HTTP/1.1 默认 keep-alive，HTTP/2 禁止该头。
func prepareSSE(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream; charset=utf-8")
	c.Header("Cache-Control", "no-cache")
	// 反向代理（nginx）默认缓冲会破坏流式输出。
	c.Header("X-Accel-Buffering", "no")
	// http.Server.WriteTimeout 是整条响应的一次性截止，Flush 不会重置它；
	// 不清除的话超过该预算的 AI 回答会被硬切断（客户端只看到 unexpected EOF）。
	if err := http.NewResponseController(c.Writer).SetWriteDeadline(time.Time{}); err != nil {
		sseWriteDeadlineWarnOnce.Do(func() {
			logger.SysError("清除流式响应写截止失败，长回答将受全局 WriteTimeout 约束: " + err.Error())
		})
	}
	c.Status(http.StatusOK)
	c.Writer.Flush()
}
