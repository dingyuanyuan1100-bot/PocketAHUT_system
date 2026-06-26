package controller

import (
	"strconv"

	"github.com/domye/campus/common"
	"github.com/domye/campus/service"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

type NotificationHandler struct {
	svc *service.NotificationService
}

func NewNotificationHandler(svc *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{svc: svc}
}

// GetLatest godoc
// @Summary 获取最新通知
// @Description 获取最新一条已发布通知，可传 since 参数（ISO时间戳）仅返回更新的通知
// @Tags 通知公告
// @Param since query string false "ISO时间戳，仅返回此时间之后的通知"
// @Success 200 {object} common.Response{data=types.LatestNotificationVO}
// @Failure 500 {object} common.Response "服务器错误"
// @Router /notification/latest [get]
func (h *NotificationHandler) GetLatest(c *gin.Context) {
	since := c.Query("since")
	n, err := h.svc.GetLatest(since)
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	// n 可能为 nil（无新通知），透传给前端
	common.Success(c, n)
}

// List godoc
// @Summary 通知列表
// @Description 查询通知列表，支持分页和状态筛选
// @Tags 通知公告
// @Security AdminAuth
// @Param page query int false "页码"
// @Param size query int false "每页条数"
// @Param status query string false "状态: draft/published"
// @Success 200 {object} common.Response{data=types.PaginatedRows}
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/notification [get]
func (h *NotificationHandler) List(c *gin.Context) {
	var q types.NotificationQuery
	q.Page = getPage(c)
	q.Size = getSize(c)
	q.Status = c.Query("status")

	resp, err := h.svc.List(&q)
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, resp)
}

// Create godoc
// @Summary 新增通知
// @Description 创建系统通知
// @Tags 通知公告
// @Security AdminAuth
// @Param request body types.CreateNotificationReq true "通知信息"
// @Success 200 {object} common.Response{data=types.NotificationVO}
// @Failure 400 {object} common.Response "参数错误"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/notification [post]
func (h *NotificationHandler) Create(c *gin.Context) {
	var req types.CreateNotificationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if req.Title == "" {
		common.Fail(c, 400, "标题不能为空")
		return
	}
	if req.Content == "" {
		common.Fail(c, 400, "内容不能为空")
		return
	}
	n, err := h.svc.Create(&req)
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, n)
}

// Update godoc
// @Summary 编辑通知
// @Description 更新系统通知
// @Tags 通知公告
// @Security AdminAuth
// @Param id path int true "通知ID"
// @Param request body types.UpdateNotificationReq true "更新信息"
// @Success 200 {object} common.Response{data=types.NotificationVO}
// @Failure 400 {object} common.Response "参数错误"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/notification/{id} [put]
func (h *NotificationHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.Fail(c, 400, "无效的通知ID")
		return
	}
	var req types.UpdateNotificationReq
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if req.Title == "" {
		common.Fail(c, 400, "标题不能为空")
		return
	}
	if req.Content == "" {
		common.Fail(c, 400, "内容不能为空")
		return
	}
	n, err := h.svc.Update(id, &req)
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, n)
}

// Delete godoc
// @Summary 删除通知
// @Description 删除系统通知
// @Tags 通知公告
// @Security AdminAuth
// @Param id path int true "通知ID"
// @Success 200 {object} common.Response
// @Failure 400 {object} common.Response "参数错误"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /admin/notification/{id} [delete]
func (h *NotificationHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.Fail(c, 400, "无效的通知ID")
		return
	}
	if err := h.svc.Delete(id); err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, nil)
}
