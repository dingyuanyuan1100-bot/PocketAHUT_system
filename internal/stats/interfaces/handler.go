package interfaces

import (
	"github.com/domye/campus/internal/shared"
	"github.com/domye/campus/internal/stats/application"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/response"
)

// Handler 监控统计 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建监控统计处理器
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

// GetSummary 获取监控概览
func (h *Handler) GetSummary(c *gin.Context) {
	resp, err := h.svc.GetSummary(c.Request.Context())
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, resp)
}

// GetLoginLogs 查询登录日志
func (h *Handler) GetLoginLogs(c *gin.Context) {
	var q application.LoginLogQuery
	q.Page = shared.GetPage(c)
	q.Size = shared.GetSize(c)
	q.UserID = c.Query("user_id")
	q.Type = shared.ParseIntQuery(c.Query("type"))
	q.StartDate = c.Query("start_date")
	q.EndDate = c.Query("end_date")

	successStr := c.Query("success")
	switch successStr {
	case "1", "true":
		v := 1
		q.Success = &v
	case "0", "false":
		v := 0
		q.Success = &v
	}

	resp, err := h.svc.GetLoginLogs(c.Request.Context(), &q)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, resp)
}

// GetOperationLogs 查询操作日志
func (h *Handler) GetOperationLogs(c *gin.Context) {
	var q application.OperationLogQuery
	q.Page = shared.GetPage(c)
	q.Size = shared.GetSize(c)
	q.UserID = c.Query("user_id")
	q.Action = c.Query("action")
	q.Type = shared.ParseIntQuery(c.Query("type"))
	q.StartDate = c.Query("start_date")
	q.EndDate = c.Query("end_date")

	successStr := c.Query("success")
	switch successStr {
	case "1", "true":
		v := 1
		q.Success = &v
	case "0", "false":
		v := 0
		q.Success = &v
	}

	resp, err := h.svc.GetOperationLogs(c.Request.Context(), &q)
	if err != nil {
		response.Fail(c, 500, err.Error())
		return
	}
	response.Success(c, resp)
}
