package controller

import (
	"fmt"
	"strconv"

	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/model"
	"github.com/domye/campus/service"
	"github.com/gin-gonic/gin"
)

type CommentHandler struct {
	svc *service.CommentService
}

func NewCommentHandler(svc *service.CommentService) *CommentHandler {
	return &CommentHandler{svc: svc}
}

type createCommentRequest struct {
	Content string `json:"content" binding:"required"`
}

type approveCommentRequest struct {
	Status int `json:"status" binding:"required"`
}

// Create 发表评论
func (h *CommentHandler) Create(c *gin.Context) {
	windowID, err := strconv.Atoi(c.Param("id"))
	if err != nil || windowID <= 0 {
		common.Fail(c, 400, "无效的窗口ID")
		return
	}
	userID, err := middleware.GetUserIDInt(c)
	if err != nil || userID <= 0 {
		common.Fail(c, 401, "未登录")
		return
	}
	var req createCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	comment, err := h.svc.Create(c.Request.Context(), windowID, userID, req.Content)
	if err != nil {
		common.Fail(c, 400, err.Error())
		return
	}
	common.Success(c, comment)
}

// List 获取窗口评论列表
func (h *CommentHandler) List(c *gin.Context) {
	windowID, err := strconv.Atoi(c.Param("id"))
	if err != nil || windowID <= 0 {
		common.Fail(c, 400, "无效的窗口ID")
		return
	}
	page := getPage(c)
	size := getSize(c)
	currentUserID, _ := middleware.GetUserIDInt(c)

	total, list, err := h.svc.ListByWindow(c.Request.Context(), windowID, page, size, currentUserID)
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, map[string]any{"total": total, "rows": list})
}

// Delete 删除自己的评论
func (h *CommentHandler) Delete(c *gin.Context) {
	commentID, err := strconv.Atoi(c.Param("commentId"))
	if err != nil || commentID <= 0 {
		common.Fail(c, 400, "无效的评论ID")
		return
	}
	userID, err := middleware.GetUserIDInt(c)
	if err != nil || userID <= 0 {
		common.Fail(c, 401, "未登录")
		return
	}
	if err := h.svc.Delete(c.Request.Context(), commentID, userID); err != nil {
		common.Fail(c, 400, err.Error())
		return
	}
	common.Success(c, nil)
}

// AdminDelete 管理员删除评论
func (h *CommentHandler) AdminDelete(c *gin.Context) {
	commentID, err := strconv.Atoi(c.Param("commentId"))
	if err != nil || commentID <= 0 {
		common.Fail(c, 400, "无效的评论ID")
		return
	}
	if err := h.svc.AdminDelete(c.Request.Context(), commentID); err != nil {
		common.Fail(c, 400, err.Error())
		return
	}
	common.Success(c, nil)
}

// AdminApprove 管理员审核评论
func (h *CommentHandler) AdminApprove(c *gin.Context) {
	commentID, err := strconv.Atoi(c.Param("commentId"))
	if err != nil || commentID <= 0 {
		common.Fail(c, 400, "无效的评论ID")
		return
	}
	var req approveCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if err := h.svc.AdminApprove(c.Request.Context(), commentID, req.Status); err != nil {
		common.Fail(c, 400, err.Error())
		return
	}
	common.Success(c, nil)
}

// AdminList 管理员评论列表
func (h *CommentHandler) AdminList(c *gin.Context) {
	page := getPage(c)
	size := getSize(c)
	db := model.GetDB().WithContext(c.Request.Context())

	countQ := db.Model(&model.Comment{}).Joins("LEFT JOIN windows ON windows.id = comments.window_id")
	if s := c.Query("status"); s != "" {
		if v, e := strconv.Atoi(s); e == nil {
			countQ = countQ.Where("comments.status = ?", v)
		}
	}
	var total int64
	if err := countQ.Count(&total).Error; err != nil {
		common.Fail(c, 500, err.Error())
		return
	}

	type row struct {
		model.Comment
		WindowName string `json:"window_name"`
		CanteenID  int    `json:"canteen_id"`
		CampusID   int    `json:"campus_id"`
	}
	dataQ := db.Model(&model.Comment{}).
		Select(`comments.*, windows.name as window_name, windows.canteen_id, windows.campus_id`).
		Joins("LEFT JOIN windows ON windows.id = comments.window_id")
	if s := c.Query("status"); s != "" {
		if v, e := strconv.Atoi(s); e == nil {
			dataQ = dataQ.Where("comments.status = ?", v)
		}
	}
	var rows []row
	if err := dataQ.Order("comments.created_at desc").Offset((page - 1) * size).Limit(size).Scan(&rows).Error; err != nil {
		common.Fail(c, 500, err.Error())
		return
	}

	type vo struct {
		ID          int    `json:"id"`
		UserID      int    `json:"user_id"`
		Username    string `json:"username"`
		Content     string `json:"content"`
		Status      int    `json:"status"`
		CreatedAt   string `json:"created_at"`
		WindowID    int    `json:"window_id"`
		WindowName  string `json:"window_name"`
		CanteenName string `json:"canteen_name"`
		CampusName  string `json:"campus_name"`
	}
	result := make([]vo, len(rows))
	for i, r := range rows {
		uname := "匿名用户"
		if u, e := model.GetUserByID(c.Request.Context(), fmt.Sprintf("%d", r.UserID)); e == nil {
			uname = u.Username
		}
		result[i] = vo{
			ID:          r.ID,
			UserID:      r.UserID,
			Username:    uname,
			Content:     r.Content,
			Status:      r.Status,
			CreatedAt:   r.CreatedAt.Format("2006-01-02 15:04:05"),
			WindowID:    r.WindowID,
			WindowName:  r.WindowName,
			CanteenName: model.CanteenNames[r.CanteenID],
			CampusName:  model.CampusNames[r.CampusID],
		}
	}
	common.Success(c, map[string]any{"total": total, "rows": result})
}

// Random 随机获取已通过评论
func (h *CommentHandler) Random(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))
	list, err := h.svc.Random(c.Request.Context(), limit)
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, list)
}
