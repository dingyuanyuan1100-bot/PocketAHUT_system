package middleware

import (
	"fmt"

	"github.com/domye/campus/pkg/logger"
	"github.com/gin-gonic/gin"
)

// ConfigureTrustedProxies 把「可信反向代理」这一约束固化到引擎上。
//
// gin 默认信任全部代理（trustedProxies = 0.0.0.0/0, ::/0），此时 ClientIP() 直接取
// 客户端可自填的 X-Forwarded-For，导致：
//   - per-IP 限流可被伪造头绕过（每请求换一个 IP 就是一个新令牌桶）；
//   - 日志/错误聚合/登录审计记录的来源 IP 不可信。
//
// proxies 为空表示不信任任何代理（ClientIP 取 TCP 对端地址）——直连部署的正确取值；
// 前方有 nginx/网关时必须显式列出其网段。
func ConfigureTrustedProxies(engine *gin.Engine, proxies []string) error {
	if err := engine.SetTrustedProxies(proxies); err != nil {
		return fmt.Errorf("设置可信代理失败: %w", err)
	}
	logger.SysLog(fmt.Sprintf("客户端 IP 信任策略: %s", describeTrustedProxies(proxies)))
	return nil
}

// describeTrustedProxies 生成可观测的信任策略描述。
func describeTrustedProxies(proxies []string) string {
	if len(proxies) == 0 {
		return "仅 TCP 对端（忽略 X-Forwarded-For）"
	}
	return fmt.Sprintf("采信来自 %v 的 X-Forwarded-For", proxies)
}
