package controller

import (
	"github.com/domye/campus/common"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
	"github.com/domye/campus/types"
	"github.com/gin-gonic/gin"
)

type VoteHandler struct {
	svc *service.VoteService
}

func NewVoteHandler(svc *service.VoteService) *VoteHandler {
	return &VoteHandler{svc: svc}
}

// GetTasks godoc
// @Summary 获取当日打分任务
// @Description 获取当前用户当日的 10 组窗口配对任务，首次调用自动生成
// @Tags 打分排行
// @Security BearerAuth
// @Success 200 {object} common.Response{data=[]types.VoteTaskVO}
// @Failure 401 {object} common.Response "未登录"
// @Failure 500 {object} common.Response "服务器错误"
// @Router /vote/tasks [get]
func (h *VoteHandler) GetTasks(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	tasks, err := h.svc.GetOrCreateTasks(userID)
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, tasks)
}

// Submit godoc
// @Summary 提交打分
// @Description 提交一组或多组窗口打分（支持部分提交），后端校验总和=10、防刷、同质化检测
// @Tags 打分排行
// @Security BearerAuth
// @Param request body types.VoteSubmitRequest true "打分任务列表"
// @Success 200 {object} common.Response
// @Failure 400 {object} common.Response "参数错误或校验失败"
// @Failure 401 {object} common.Response "未登录"
// @Router /vote/submit [post]
func (h *VoteHandler) Submit(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		common.FailUnauthorized(c, "未登录")
		return
	}

	var req types.VoteSubmitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, 400, "参数错误: "+err.Error())
		return
	}
	if len(req.Tasks) == 0 {
		common.Fail(c, 400, "请至少提交一组打分")
		return
	}

	if err := h.svc.SubmitVotes(userID, &req); err != nil {
		common.Fail(c, 400, err.Error())
		return
	}
	common.Success(c, nil)
}

// GetRankings godoc
// @Summary 窗口排行榜
// @Description 获取窗口综合评分排行榜，支持按校区/食堂筛选
// @Tags 打分排行
// @Security BearerAuth
// @Param campus_id query int false "校区ID"
// @Param cafeteria_id query int false "食堂ID"
// @Param page query int false "页码"
// @Param size query int false "每页条数"
// @Success 200 {object} common.Response{data=types.PaginatedRows}
// @Failure 500 {object} common.Response "服务器错误"
// @Router /vote/rankings [get]
func (h *VoteHandler) GetRankings(c *gin.Context) {
	var q types.VoteRankingQuery
	q.Page = getPage(c)
	q.Size = getSize(c)
	q.CampusID = parseIntQuery(c.Query("campus_id"))
	q.CafeteriaID = parseIntQuery(c.Query("cafeteria_id"))

	resp, err := h.svc.GetRankings(&q)
	if err != nil {
		common.Fail(c, 500, err.Error())
		return
	}
	common.Success(c, resp)
}

// RefreshRankings godoc
// @Summary 刷新排行榜
// @Description 手动触发窗口评分聚合计算（贝叶斯平滑），仅管理员可调用
// @Tags 打分排行
// @Security AdminAuth
// @Success 200 {object} common.Response
// @Failure 401 {object} common.Response "未授权"
// @Router /admin/vote/refresh-rankings [post]
func (h *VoteHandler) RefreshRankings(c *gin.Context) {
	h.svc.RefreshRankings()
	common.Success(c, "排行已刷新")
}
