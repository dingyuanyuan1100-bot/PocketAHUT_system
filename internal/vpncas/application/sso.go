package application

import (
	"context"
	"errors"
	"net/url"
	"regexp"

	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
	"github.com/domye/campus/pkg/apperror"
)

// jwxtAppTokenRe 提取 loginSso 返回 HTML 中内嵌的 HS512 JWT token
var jwxtAppTokenRe = regexp.MustCompile(`casLogin\?token=([^&'"\s]+)`)

// loginViaJwxtAppSSO 通过 VPN CAS 会话自动登录 jwxtapp 并提取 JWT token
func (s *Service) loginViaJwxtAppSSO(ctx context.Context, vpnCookies map[string]string) (string, error) {
	casInfo, ok := vpncasDomain.VpnHashMapping["cas"]
	if !ok {
		return "", errors.New("缺少 cas 映射")
	}
	service := url.QueryEscape(vpncasDomain.JwxtAppSsoPath)
	casURL := buildCasLoginURL(casInfo, service)

	body, err := s.vpnClient.ProxyRequest(ctx, "GET", casURL, vpnCookies, nil, nil)
	if err != nil {
		return "", apperror.WrapAppError(apperror.ErrCodeUpstreamError, "jwxtapp SSO 触发请求失败", err)
	}

	m := jwxtAppTokenRe.FindSubmatch(body)
	if len(m) < 2 {
		return "", apperror.NewAppError(apperror.ErrCodeUpstreamError, "jwxtapp SSO 未返回 token")
	}
	return string(m[1]), nil
}
