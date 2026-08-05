package client

import (
	"fmt"
	"strings"

	"github.com/go-resty/resty/v2"
)

// doByMethod 按 HTTP 方法分发 resty 请求。
func doByMethod(req *resty.Request, method, path string) (*resty.Response, error) {
	switch strings.ToUpper(method) {
	case "GET":
		return req.Get(path)
	case "POST":
		return req.Post(path)
	default:
		return nil, fmt.Errorf("不支持的请求方法: %s", method)
	}
}
