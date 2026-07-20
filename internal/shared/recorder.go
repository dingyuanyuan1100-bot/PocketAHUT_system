package shared

import (
	"github.com/domye/campus/logger"
	logDB "github.com/domye/campus/storage/database/log"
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
	LoginTypePassword LoginType = iota + 1 // 1-密码登录
	LoginTypeWeChat                        // 2-微信登录
	LoginTypeRegister                      // 3-注册
	LoginTypeVpnCas                        // 4-VPN 网关登录
	LoginTypeJwxt                          // 5-教务系统登录
	LoginTypeDorm                          // 6-晚寝系统登录
	LoginTypeElectricity                   // 7-电费系统登录
)

// Recorder 操作/登录日志记录器接口
// 各业务模块统一通过此接口记录关键操作
type Recorder interface {
	RecordLogin(p *LoginParams)
	RecordOp(p *OpParams)
}

// recorderImpl Recorder 的默认实现
type recorderImpl struct {
	logger *logger.Logger
}

// NewRecorder 创建日志记录器
func NewRecorder() Recorder {
	return &recorderImpl{}
}

// InjectRecorderLogger 向 Recorder 注入 Logger 实例（DI 使用）。
// 如果 r 不是内部 *recorderImpl 类型，静默忽略。
func InjectRecorderLogger(r Recorder, l *logger.Logger) {
	if impl, ok := r.(*recorderImpl); ok {
		impl.logger = l
	}
}

// LoginParams 登录日志参数
type LoginParams struct {
	UserID     string
	Username   string
	IP         string
	UserAgent  string
	LoginType  LoginType
	Success    int  // 1-成功 0-失败
	FailReason string
}

// OpParams 操作日志参数
type OpParams struct {
	UserID       string
	Username     string
	IP           string
	OpType       OpType
	Action       string
	Detail       string   // 请求内容 / 操作详情 JSON
	Success      int      // 1-成功 0-失败
	ErrorMessage string   // 错误信息（失败时记录）
}

// RecordLogin 记录登录日志
func (r *recorderImpl) RecordLogin(p *LoginParams) {
	if r.logger != nil {
		r.logger.Push(logDB.LoginLog{
			UserID:     p.UserID,
			Username:   p.Username,
			IP:         p.IP,
			UserAgent:  p.UserAgent,
			Type:       int(p.LoginType),
			Success:    p.Success,
			FailReason: strPtr(p.FailReason),
		})
		return
	}
	// 后备：使用全局 Push（兼容未注入 DI 的场景）
	logger.Push(logDB.LoginLog{
		UserID:     p.UserID,
		Username:   p.Username,
		IP:         p.IP,
		UserAgent:  p.UserAgent,
		Type:       int(p.LoginType),
		Success:    p.Success,
		FailReason: strPtr(p.FailReason),
	})
}

// strPtr 返回字符串指针（避免依赖 common 包导致循环引用）
func strPtr(s string) *string {
	return &s
}

// RecordOp 记录操作日志（含成功/失败状态和请求内容）
func (r *recorderImpl) RecordOp(p *OpParams) {
	if r.logger != nil {
		r.logger.Push(logDB.OperationLog{
			UserID:       p.UserID,
			Username:     p.Username,
			IP:           p.IP,
			Type:         int(p.OpType),
			Action:       p.Action,
			Detail:       p.Detail,
			Success:      p.Success,
			ErrorMessage: strPtr(p.ErrorMessage),
		})
		return
	}
	// 后备：使用全局 Push
	logger.Push(logDB.OperationLog{
		UserID:       p.UserID,
		Username:     p.Username,
		IP:           p.IP,
		Type:         int(p.OpType),
		Action:       p.Action,
		Detail:       p.Detail,
		Success:      p.Success,
		ErrorMessage: strPtr(p.ErrorMessage),
	})
}
