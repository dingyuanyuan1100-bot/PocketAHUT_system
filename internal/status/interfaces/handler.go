package interfaces

import (
	"github.com/domye/campus/internal/status/application"
	"github.com/domye/campus/internal/status/domain"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// Handler 监控统计 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建监控统计处理器
func NewHandler(svc *application.Service) *Handler {
	return &Handler{svc: svc}
}

// parseSuccessQuery 解析 success 查询参数：1/true → 1，0/false → 0，其余（含空）→ nil 表示不过滤。
func parseSuccessQuery(c *gin.Context) *int {
	switch c.Query("success") {
	case "1", "true":
		v := 1
		return &v
	case "0", "false":
		v := 0
		return &v
	}
	return nil
}

// GetLoginLogs godoc
// @Summary 查询登录日志
// @Description 查询用户登录日志，支持多维度筛选
// @Tags 监控统计
// @Security AdminAuth
// @Param user_id query string false "用户ID"
// @Param type query int false "登录类型"
// @Param success query string false "登录结果：1(成功)/0(失败)"
// @Param start_date query string false "开始日期"
// @Param end_date query string false "结束日期"
// @Param page query int false "页码"
// @Param size query int false "每页条数"
// @Success 200 {object} response.Response{data=object}
// @Failure 500 {object} response.Response "服务器错误"
// @Router /admin/stats/login-logs [get]
func (h *Handler) GetLoginLogs(c *gin.Context) {
	var q domain.LoginLogQuery
	q.Page = httputil.GetPage(c)
	q.Size = httputil.GetSize(c)
	q.UserID = c.Query("user_id")
	q.Type = httputil.ParseIntQuery(c.Query("type"))
	q.StartDate = c.Query("start_date")
	q.EndDate = c.Query("end_date")

	q.Success = parseSuccessQuery(c)

	resp, err := h.svc.GetLoginLogs(c.Request.Context(), &q)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeInternal, "内部错误", err))
		return
	}
	response.Success(c, resp)
}

// GetOperationLogs godoc
// @Summary 查询操作日志
// @Description 查询用户操作日志，支持多维度筛选
// @Tags 监控统计
// @Security AdminAuth
// @Param user_id query string false "用户ID"
// @Param action query string false "操作类型"
// @Param type query int false "操作类型编码"
// @Param success query string false "操作结果：1(成功)/0(失败)"
// @Param start_date query string false "开始日期"
// @Param end_date query string false "结束日期"
// @Param page query int false "页码"
// @Param size query int false "每页条数"
// @Success 200 {object} response.Response{data=object}
// @Failure 500 {object} response.Response "服务器错误"
// @Router /admin/stats/operation-logs [get]
func (h *Handler) GetOperationLogs(c *gin.Context) {
	var q domain.OperationLogQuery
	q.Page = httputil.GetPage(c)
	q.Size = httputil.GetSize(c)
	q.UserID = c.Query("user_id")
	q.Action = c.Query("action")
	q.Type = httputil.ParseIntQuery(c.Query("type"))
	q.StartDate = c.Query("start_date")
	q.EndDate = c.Query("end_date")

	q.Success = parseSuccessQuery(c)

	resp, err := h.svc.GetOperationLogs(c.Request.Context(), &q)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeInternal, "内部错误", err))
		return
	}
	response.Success(c, resp)
}
