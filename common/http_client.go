package common

import (
	"time"

	"github.com/domye/campus/env"
	"github.com/go-resty/resty/v2"
)

const (
	DefaultHTTPTimeout = 10 * time.Second
	DefaultRetryCount = 2
	DefaultRetryWaitTime = 500 * time.Millisecond
)

func InjectForgedIpHeaders(c *resty.Client, req *resty.Request) error {
	ip := RandomIpAddrV4()
			req.SetHeaders(map[string]string{
				"X-Forwarded-For": ip,
				"X-Real-IP":       ip,
				"Remote-Addr":     ip,
			})
			return nil
}

// 根据环境变量 CLIENT_HTTP_PROXY 设置代理
func SetProxyFromEnv(c *resty.Client) *resty.Client {
	if proxyURL := env.ClientHTTPProxy(); proxyURL != "" {
		c.SetProxy(proxyURL)
	}

	return c
}
