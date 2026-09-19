package interfaces

import (
	"net/http"
	"strconv"
	"time"

	dpaiApp "github.com/domye/campus/internal/dpai/application"
	dpaiDomain "github.com/domye/campus/internal/dpai/domain"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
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

// ---------- JSON 端点 ----------

// GetConversation godoc
// @Summary 获取当前用户的安工小智会话
// @Tags 安工小智
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.Response{data=ConversationResponse}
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
// @Tags 安工小智
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.Response{data=ConversationResponse}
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
// @Router /dpai/conversation/messages [get]
func (h *Handler) GetHistory(c *gin.Context) {
	userID, ok := middleware.MustGetUserIDInt(c)
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.Query("page"))
	size, _ := strconv.Atoi(c.Query("size"))
	conversationID := c.Query("conversationId")

	records, appErr := h.svc.History(c.Request.Context(), userID, conversationID, page, size)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, HistoryResponse{Records: records})
}

// HistoryResponse 历史消息响应。
type HistoryResponse struct {
	Records []dpaiDomain.ChatRecord `json:"records"`
}

// GetClientList godoc
// @Summary 查询对话列表
// @Tags 安工小智
// @Security BearerAuth
// @Produce json
// @Param page query int false "页码，从 1 开始"
// @Param size query int false "每页条数，默认 20，上限 50"
// @Success 200 {object} response.Response{data=ClientListResponse}
// @Router /dpai/conversation/list [get]
func (h *Handler) GetClientList(c *gin.Context) {
	userID, ok := middleware.MustGetUserIDInt(c)
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.Query("page"))
	size, _ := strconv.Atoi(c.Query("size"))

	convs, appErr := h.svc.ClientList(c.Request.Context(), userID, page, size)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, ClientListResponse{Conversations: convs})
}

// ClientListResponse 对话列表响应。
type ClientListResponse struct {
	Conversations []dpaiDomain.ClientConversation `json:"conversations"`
}

// ---------- OpenAI Chat Completions 端点 ----------

// Chat godoc
// @Summary 与安工小智对话（OpenAI Chat Completions 兼容）
// @Tags 安工小智
// @Security BearerAuth
// @Accept json
// @Produce text/event-stream
// @Param request body chatCompletionRequest true "对话请求"
// @Success 200 {string} string "SSE 流或 chat.completion 对象"
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未登录"
// @Failure 502 {object} response.Response "上游不可用"
// @Router /dpai/v1/chat/completions [post]
func (h *Handler) Chat(c *gin.Context) {
	userID, ok := middleware.MustGetUserIDInt(c)
	if !ok {
		return
	}
	var req chatCompletionRequest
	if !httputil.BindJSON(c, &req) {
		return
	}
	prompt, reason := req.userPrompt()
	if prompt == "" {
		writeOpenAIError(c, http.StatusBadRequest, reason)
		return
	}
	model := req.Model
	if model == "" {
		model = defaultCompletionModel
	}
	if req.Stream == nil || *req.Stream {
		h.streamCompletion(c, userID, prompt, model)
		return
	}
	h.completeOnce(c, userID, prompt, model)
}

func (h *Handler) streamCompletion(c *gin.Context, userID int, prompt, model string) {
	ctx := c.Request.Context()
	if _, appErr := h.svc.Conversation(ctx, userID); appErr != nil {
		writeOpenAIError(c, apperror.CodeToHTTPStatus(appErr.Code), appErr.Message)
		return
	}

	prepareSSE(c)
	stream := newChatCompletionStream(c.Writer, model, time.Now())
	stream.Start()
	c.Writer.Flush()

	appErr := h.svc.SendMessageStream(ctx, userID, prompt, func(chunk dpaiDomain.Chunk) bool {
		keepGoing := stream.Chunk(chunk)
		c.Writer.Flush()
		return keepGoing
	})
	if appErr != nil {
		_ = stream.Fail(appErr.Message)
		c.Writer.Flush()
	}
}

func (h *Handler) completeOnce(c *gin.Context, userID int, prompt, model string) {
	content, usage, appErr := h.svc.SendMessageCollect(c.Request.Context(), userID, prompt)
	if appErr != nil {
		writeOpenAIError(c, apperror.CodeToHTTPStatus(appErr.Code), appErr.Message)
		return
	}
	now := time.Now()
	c.JSON(http.StatusOK, chatCompletionResponse{
		ID:      newCompletionID(now),
		Object:  objectChatCompletion,
		Created: now.Unix(),
		Model:   model,
		Choices: []chatCompletion{{
			Index:        0,
			Message:      chatDelta{Role: roleAssistant, Content: content},
			FinishReason: finishReasonStop,
		}},
		Usage: &usage,
	})
}
