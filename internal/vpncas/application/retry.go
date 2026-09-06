package application

import (
	"context"
	"maps"
	"time"

	"github.com/domye/campus/internal/client"
	vpncasParser "github.com/domye/campus/internal/vpncas/infrastructure/parser"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/logger"
	"github.com/domye/campus/pkg/operationoutcome"
	extSysUserCache "github.com/domye/campus/storage/redis/ext_sys_user"
)

// ProxyRaw 发送一次原始 VPN 代理请求（不含重试/会话管理），供 adapter 内部流程使用。
func (s *Service) ProxyRaw(ctx context.Context, method, url string, cookies map[string]string, formBody, headers map[string]string) ([]byte, error) {
	return s.vpnClient.ProxyRequest(ctx, method, url, cookies, formBody, headers)
}

// Proxy 通过 VPN 代理请求，遇登录页/session 过期自动重登重试（首次不等待，重试指数退避）
// 保留本地循环而非套用 client.RetryWithSession：本编排有两个恢复通道（登录页清凭证重登、
// 业务 session 过期合并重登 cookies），且 cookies 生命周期由调用方显式传入管理，二者差异
// 真实存在，强行统一会造出带状态机的浅抽象。
func (s *Service) Proxy(ctx context.Context, req VpnProxyRequest) ([]byte, error) {
	// cookies 首轮取自调用方显式传入（含目标系统同步结果）；nil 时走 EnsureSession。
	// 会话失效/重登后置 nil，下一轮 EnsureSession 读取新凭证，不残留过期 cookies。
	cookies := req.Cookies
	for i := range 5 {
		if i > 0 {
			// 重试退避: 200ms → 400ms → 800ms → 1.6s，首次请求不等待
			time.Sleep(client.BackoffDelay(i, 200*time.Millisecond))
		}
		vpnCookies := cookies
		if vpnCookies == nil {
			var err error
			vpnCookies, err = s.EnsureSession(ctx, req.UserID, req.VpnUser, req.VpnPass)
			if err != nil {
				return nil, err
			}
		}

		body, err := s.vpnClient.ProxyRequest(ctx, req.Method, req.URL, vpnCookies, req.FormBody, req.Headers)
		if err != nil {
			return nil, operationoutcome.MarkIfMutation(err, req.Mutation)
		}

		// VPN 会话失效：丢弃调用方 cookies，清凭证后下轮 EnsureSession 自动重登
		if vpncasParser.IsVpnLoginPage(body) {
			if err := s.sysCredRepo.Delete(ctx, req.UserID, extSysUserCache.VpnCasSysCode); err != nil {
				logger.SysError("清除过期 VPN 凭证失败: " + err.Error())
			}
			cookies = nil
			continue
		}

		// 业务侧 session 过期：调用方提供的重登回调
		if req.IsExpired != nil && req.IsExpired(body) {
			if req.ReLogin == nil {
				return nil, apperror.NewAppError(apperror.ErrCodeInternal, "session 过期但未提供重登回调")
			}
			freshCookies, err := req.ReLogin(ctx)
			if err != nil {
				return nil, err
			}
			// ReLogin 返回含业务会话的合并 cookies。显式持久化到用户条目，
			// 下一轮用合并后的 cookies 继续；不依赖 ReLogin 内部的隐式持久化副作用。
			if len(freshCookies) > 0 {
				if err := s.SaveCookiesWithCode(ctx, req.UserID, extSysUserCache.VpnCasSysCode, freshCookies); err != nil {
					return nil, apperror.WrapAppError(apperror.ErrCodeInternal, "保存重登会话失败", err)
				}
				maps.Copy(vpnCookies, freshCookies)
			}
			cookies = vpnCookies
			continue
		}

		return body, nil
	}
	return nil, apperror.NewAppError(apperror.ErrCodeUnauthorized, "登录凭证异常，请重新绑定教务系统")
}
