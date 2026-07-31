package application

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/domye/campus/internal/client"
	"github.com/domye/campus/internal/library/infrastructure/parser"
	"github.com/domye/campus/pkg/apperror"
	"github.com/domye/campus/pkg/httputil"
	"github.com/go-resty/resty/v2"
)

const (
	searchURI = "/wsearch.action"
	detailURI = "/wdetail.action"
)

// Service 图书馆检索服务
type Service struct {
	client *resty.Client
}

// NewService 创建图书馆检索服务
func NewService(restyClient *resty.Client) *Service {
	return &Service{client: restyClient}
}

// SearchBooks 检索图书
func (s *Service) SearchBooks(keyword string, page int) (*SearchResponse, error) {
	params := url.Values{}
	params.Set("q", keyword)
	params.Set("t", "any")
	page = httputil.NormalizePage(page)
	params.Set("page", strconv.Itoa(page))

	searchURL := client.LibraryBaseURL + searchURI + "?" + params.Encode()
	resp, err := s.client.R().Get(searchURL)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "请求图书馆检索接口失败", err)
	}

	return parser.ParseSearchResults(string(resp.Body()), page)
}

// GetBookDetail 获取图书详情
func (s *Service) GetBookDetail(id string) (*BookDetail, error) {
	detailURL := fmt.Sprintf("%s%s?id=%s", client.LibraryBaseURL, detailURI, url.QueryEscape(id))
	resp, err := s.client.R().Get(detailURL)
	if err != nil {
		return nil, apperror.WrapAppError(apperror.ErrCodeUpstreamError, "请求图书馆详情接口失败", err)
	}

	return parser.ParseBookDetail(string(resp.Body()), id)
}
