package interfaces

import (
	"github.com/domye/campus/internal/electricity/application"
	"github.com/domye/campus/middleware"
	"github.com/gin-gonic/gin"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/response"
)

// Handler 电费 HTTP 处理器
type Handler struct {
	svc *application.Service
}

// NewHandler 创建电费处理器
func NewHandler(s *application.Service) *Handler {
	return &Handler{svc: s}
}

// GetDormBuildingList 获取楼栋列表
func (h *Handler) GetDormBuildingList(c *gin.Context) {
	xiaoqu := c.Query("xiaoqu")
	if xiaoqu == "" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeMissingParam, "缺少校区参数"))
		return
	}
	if xiaoqu != "OldS" && xiaoqu != "NewS" {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "校区代码无效，可选值: OldS(本部), NewS(东区)"))
		return
	}

	result, err := h.svc.GetDormBuildingList(xiaoqu)
	if err != nil {
		response.FailWithError(c, err)
		return
	}
	response.Success(c, result)
}

// GetBalance 查询电费余额
func (h *Handler) GetBalance(c *gin.Context) {
	userID, err := middleware.GetUserIDInt(c)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidUserID, "用户ID格式错误"))
		return
	}

	result, appErr := h.svc.GetBalanceByUser(c.Request.Context(), userID)
	if appErr != nil {
		response.FailWithError(c, appErr)
		return
	}
	response.Success(c, result)
}
