package interfaces

import (
	chaoxingApp "github.com/domye/campus/internal/chaoxing/application"
	dormApp "github.com/domye/campus/internal/dorm/application"
	jwxtApp "github.com/domye/campus/internal/jwxt/application"
	userApp "github.com/domye/campus/internal/user/application"
	vpncasApp "github.com/domye/campus/internal/vpncas/application"
	"github.com/domye/campus/middleware"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/response"
	"github.com/gin-gonic/gin"
)

// SysBindHandler 系统绑定 HTTP 处理器。
type SysBindHandler struct {
	svc         *userApp.Service
	dormSvc     *dormApp.Service
	jwxtSvc     *jwxtApp.Service
	vpnCasSvc   *vpncasApp.Service
	chaoxingSvc *chaoxingApp.Service
}

// NewSysBindHandler 创建系统绑定 HTTP 处理器。
func NewSysBindHandler(svc *userApp.Service, dormSvc *dormApp.Service, jwxtSvc *jwxtApp.Service, vpnCasSvc *vpncasApp.Service, chaoxingSvc *chaoxingApp.Service) *SysBindHandler {
	return &SysBindHandler{
		svc:         svc,
		dormSvc:     dormSvc,
		jwxtSvc:     jwxtSvc,
		vpnCasSvc:   vpnCasSvc,
		chaoxingSvc: chaoxingSvc,
	}
}

// ========================
// 系统绑定（宿舍/教务/VPN）
// ========================

// SysBind godoc
// @Summary 绑定系统
// @Description 绑定第三方系统账号
// @Tags 用户
// @Security BearerAuth
// @Param request body userApp.BindRequest true "绑定信息"
// @Success 200 {object} response.Response{data=domain.DormBindResponse}
// @Failure 400 {object} response.Response "参数错误或绑定失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /user/sys/bind [post]
func (h *SysBindHandler) SysBind(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req userApp.BindRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	switch req.SysCode {
	case constants.DormSysCode:
		if h.dormSvc == nil {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, "宿舍服务未初始化"))
			return
		}
		appResult, appErr := h.dormSvc.BindDorm(c.Request.Context(), userID, req.Account, req.Password)
		if appErr != nil {
			response.FailWithError(c, appErr)
			return
		}
		response.Success(c, appResult)

	case constants.ChaoxingSysCode:
		if h.chaoxingSvc == nil {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, "学习通服务未初始化"))
			return
		}
		if err := h.chaoxingSvc.BindChaoxing(c.Request.Context(), userID, req.Account, req.Password); err != nil {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBindFailed, "绑定失败: "+err.Error()))
			return
		}
		response.Success(c, gin.H{"message": "绑定成功"})

	case constants.JwxtSysCode:
		if h.jwxtSvc == nil {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, "教务服务未初始化"))
			return
		}
		result, err := h.jwxtSvc.BindJwxt(c.Request.Context(), userID, req.Account, req.Password)
		if err != nil {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBindFailed, "绑定失败: "+err.Error()))
			return
		}
		response.Success(c, result)

	case constants.VpnCasSysCode:
		if h.vpnCasSvc == nil {
			response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInternal, "VPN服务未初始化"))
			return
		}
		appResult, appErr := h.vpnCasSvc.Bind(c.Request.Context(), userID, req.Account, req.Password)
		if appErr != nil {
			response.FailWithError(c, appErr)
			return
		}
		response.Success(c, appResult)

	default:
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "不支持的系统类型"))
	}
}

// SysList godoc
// @Summary 获取系统列表
// @Description 获取用户已绑定的系统列表
// @Tags 用户
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=object}
// @Failure 401 {object} response.Response "未登录"
// @Failure 500 {object} response.Response "服务器错误"
// @Router /user/sys/list [get]
func (h *SysBindHandler) SysList(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	data, err := h.svc.ListSysBinds(c.Request.Context(), userID)
	if err != nil {
		response.FailWithError(c, apperror.WrapAppError(apperror.ErrCodeDBError, "获取系统列表失败: "+err.Error(), err))
		return
	}

	response.Success(c, data)
}

// SysStatus godoc
// @Summary 获取系统状态
// @Description 获取指定系统的绑定状态
// @Tags 用户
// @Security BearerAuth
// @Param sys_code query string true "系统代码"
// @Success 200 {object} response.Response{data=string}
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未登录"
// @Router /user/sys/status [get]
func (h *SysBindHandler) SysStatus(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	var req userApp.CheckBindStatusRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}
	err := h.svc.CheckBindStatus(c.Request.Context(), userID, req.SysCode)
	if err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeNotBound, "获取绑定状态失败: "+err.Error()))
		return
	}
	response.Success(c, "绑定成功")
}

// SysUnbind godoc
// @Summary 系统解绑
// @Description 解绑第三方系统账号
// @Tags 用户
// @Security BearerAuth
// @Param request body userApp.UnbindRequest true "解绑信息"
// @Success 200 {object} response.Response{data=string}
// @Failure 400 {object} response.Response "参数错误或解绑失败"
// @Failure 401 {object} response.Response "未登录"
// @Router /user/sys/unbind [post]
func (h *SysBindHandler) SysUnbind(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	var req userApp.UnbindRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	if err := h.svc.DeleteSysBind(c.Request.Context(), userID, req.SysCode); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, "解绑失败: "+err.Error()))
		return
	}

	response.Success(c, "解绑成功")
}

// SysVpnToggle godoc
// @Summary 切换教务系统 VPN 开关
// @Description 切换教务系统请求是否通过智慧校园 VPN 代理
// @Tags 用户
// @Security BearerAuth
// @Param request body userApp.VpnToggleRequest true "VPN 开关"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未登录"
// @Router /user/sys/vpn [put]
func (h *SysBindHandler) SysVpnToggle(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		response.FailUnauthorized(c, "未登录")
		return
	}

	var req userApp.VpnToggleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeInvalidParam, "参数错误: "+err.Error()))
		return
	}

	if err := h.svc.ToggleVpnEnabled(c.Request.Context(), userID, req.Enabled); err != nil {
		response.FailWithError(c, apperror.NewAppError(apperror.ErrCodeBadRequest, "切换失败: "+err.Error()))
		return
	}

	response.Success(c, gin.H{"vpn_enabled": req.Enabled})
}
