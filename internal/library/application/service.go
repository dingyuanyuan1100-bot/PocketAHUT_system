package application

import (
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/domye/campus/internal/library/infrastructure/parser"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/go-resty/resty/v2"
)

const (
	baseURL   = "http://libwx.ahut.edu.cn/m/weixin"
	searchURI = "/wsearch.action"
	detailURI = "/wdetail.action"

	requestTimeout = 10 * time.Second
	userAgent      = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Mobile Safari/537.36 MicroMessenger/8.0.38.2401(0x28002658)"
)

// Service 图书馆检索服务
type Service struct {
	client *resty.Client
}

// NewService 创建图书馆检索服务
func NewService(proxyURL string) *Service {
	client := resty.New().
		SetTimeout(requestTimeout).
		SetHeaders(map[string]string{"User-Agent": userAgent})
	httputil.SetProxyFromEnv(client, proxyURL)
	return &Service{client: client}
}

// SearchBooks 检索图书
func (s *Service) SearchBooks(keyword string, page int) (*SearchResponse, error) {
	params := url.Values{}
	params.Set("q", keyword)
	params.Set("t", "any")
	if page < 1 {
		page = 1
	}
	params.Set("page", strconv.Itoa(page))

	searchURL := baseURL + searchURI + "?" + params.Encode()
	resp, err := s.client.R().Get(searchURL)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "请求图书馆检索接口失败", err)
	}

	return parser.ParseSearchResults(string(resp.Body()), page)
}

// GetBookDetail 获取图书详情
func (s *Service) GetBookDetail(id string) (*BookDetail, error) {
	detailURL := fmt.Sprintf("%s%s?id=%s", baseURL, detailURI, url.QueryEscape(id))
	resp, err := s.client.R().Get(detailURL)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "请求图书馆详情接口失败", err)
	}

	return parser.ParseBookDetail(string(resp.Body()), id)
}


