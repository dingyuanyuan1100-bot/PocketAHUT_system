package shared

import (
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/strutil"
)

// ---------- 操作日志类型（按子系统分类） ----------

type OpType int

const (
	OpTypeUser        OpType = iota + 1 // 1-用户系统
	OpTypeDorm                          // 2-晚寝系统
	OpTypeJwxt                          // 3-教务系统
	OpTypeVpnCas                        // 4-VPN 系统
	OpTypeElectricity                   // 5-电费系统
	OpTypeClassroom                     // 6-空教室查询
	OpTypeLaundry                       // 7-洗衣系统
	OpTypeNews                          // 8-新闻系统
)

// ---------- 登录日志类型 ----------

type LoginType int

const (
	LoginTypePassword    LoginType = iota + 1 // 1-密码登录
	LoginTypeWeChat                           // 2-微信登录
	LoginTypeRegister                         // 3-注册
	LoginTypeVpnCas                           // 4-VPN 网关登录
	LoginTypeJwxt                             // 5-教务系统登录
	LoginTypeDorm                             // 6-晚寝系统登录
	LoginTypeElectricity                      // 7-电费系统登录
	LoginTypeEmail                            // 8-邮箱验证码登录
	LoginTypeChaoxing                         // 9-学习通登录
)

// Recorder 操作/登录日志记录器接口
// 各业务模块统一通过此接口记录关键操作
type Recorder interface {
	RecordLogin(p *LoginParams)
	RecordOp(p *OpParams)
}

// RecordLoginResult 记录一次登录结果：err 为 nil 记成功，非 nil 记失败。
// Success/FailReason 的成对语义在此单点定义，callers 不再手写两个字面量分支。
// p.FailReason 非空时作为记录的失败原因（用于对外文案与原始 err 不一致的场景）。
func RecordLoginResult(r Recorder, p LoginParams, err error) {
	if err == nil {
		p.Success, p.FailReason = 1, ""
	} else {
		p.Success = 0
		if p.FailReason == "" {
			p.FailReason = err.Error()
		}
	}
	r.RecordLogin(&p)
}

// recorderImpl Recorder 的默认实现。
type recorderImpl struct{}

// NewRecorder 创建日志记录器。
func NewRecorder() Recorder {
	return &recorderImpl{}
}

// LoginParams 登录日志参数
type LoginParams struct {
	UserID     string
	Username   string
	IP         string
	UserAgent  string
	LoginType  LoginType
	Success    int // 1-成功 0-失败
	FailReason string
}

// OpParams 操作日志参数
type OpParams struct {
	UserID       string
	Username     string
	IP           string
	OpType       OpType
	Action       string
	Detail       string // 请求内容 / 操作详情 JSON
	Success      int    // 1-成功 0-失败
	ErrorMessage string // 错误信息（失败时记录）
}

// pushToLogger 推送日志条目到全局日志缓冲器。
func (r *recorderImpl) pushToLogger(v any) {
	logger.Push(v)
}

// RecordLogin 记录登录日志
func (r *recorderImpl) RecordLogin(p *LoginParams) {
	r.pushToLogger(logger.LoginLogEntry{
		UserID:     p.UserID,
		Username:   p.Username,
		IP:         p.IP,
		UserAgent:  p.UserAgent,
		Type:       int(p.LoginType),
		Success:    p.Success,
		FailReason: strutil.StringPtr(p.FailReason),
	})
}

// RecordOp 记录操作日志（含成功/失败状态和请求内容）
func (r *recorderImpl) RecordOp(p *OpParams) {
	r.pushToLogger(logger.OperationLogEntry{
		UserID:       p.UserID,
		Username:     p.Username,
		IP:           p.IP,
		Type:         int(p.OpType),
		Action:       p.Action,
		Detail:       p.Detail,
		Success:      p.Success,
		ErrorMessage: strutil.StringPtr(p.ErrorMessage),
	})
}
