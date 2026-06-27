package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/domye/campus/client"
	"github.com/domye/campus/common"
	"github.com/domye/campus/config"
	"github.com/domye/campus/model"
	"github.com/domye/campus/types"
	"github.com/go-resty/resty/v2"
)

const (
	jwcBaseURL    = "https://jwc.ahut.edu.cn"
	newsBaseURL   = "https://news.ahut.edu.cn"
	academicURL   = jwcBaseURL + "/index/xytz.htm"
	announceURL   = jwcBaseURL + "/index/fftz.htm"
	schoolNewsURL = newsBaseURL + "/xyyw.htm"
)

// NewsType 新闻类别
type NewsType string

const (
	NewsAcademic     NewsType = "academic"     // 学业通知
	NewsAnnouncement NewsType = "announcement" // 公告通知
	NewsSchool       NewsType = "school"       // 学校要闻
)

// NewsService 新闻服务
type NewsService struct {
	client    *resty.Client
	vpnClient *client.VpnCasClient // 可选，用于通过 VPN 代理访问内部站点
}

func NewNewsService() *NewsService {
	client := resty.New().
		SetTimeout(15 * time.Second).
		SetHeaders(map[string]string{
			"User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		})

	if proxyURL := config.ClientHTTPProxy(); proxyURL != "" {
		client.SetProxy(proxyURL)
	}

	return &NewsService{client: client}
}

// SetVpnClient 设置 VPN 客户端，启用 VPN 代理访问
func (s *NewsService) SetVpnClient(v *client.VpnCasClient) {
	s.vpnClient = v
}

// GetNews 获取指定类别的新闻列表（公开内容，无需 VPN）
func (s *NewsService) GetNews(newsType NewsType) ([]types.NewsItem, error) {
	var url string
	var parseFn func(html string) ([]types.NewsItem, error)

	switch newsType {
	case NewsAcademic:
		url = academicURL
		parseFn = func(html string) ([]types.NewsItem, error) {
			return common.ParseAcademicNotifications(html, jwcBaseURL)
		}
	case NewsAnnouncement:
		url = announceURL
		parseFn = func(html string) ([]types.NewsItem, error) {
			return common.ParseAcademicNotifications(html, jwcBaseURL)
		}
	case NewsSchool:
		url = schoolNewsURL
		parseFn = func(html string) ([]types.NewsItem, error) {
			return common.ParseSchoolNews(html, newsBaseURL)
		}
	default:
		return nil, fmt.Errorf("不支持的新闻类别: %s", newsType)
	}

	resp, err := s.client.R().Get(url)
	if err != nil {
		return nil, fmt.Errorf("获取新闻失败: %w", err)
	}

	return parseFn(resp.String())
}

// GetAllNews 获取全部类别新闻，按时间降序排列。
// 某个类别获取失败不影响其他类别，但会记录错误。
func (s *NewsService) GetAllNews() ([]types.NewsItem, error) {
	cats := []NewsType{NewsAcademic, NewsAnnouncement, NewsSchool}

	all := make([]types.NewsItem, 0)
	var errs []error
	for _, cat := range cats {
		news, err := s.GetNews(cat)
		if err != nil {
			errs = append(errs, fmt.Errorf("获取%s新闻失败: %w", cat, err))
			continue
		}
		all = append(all, news...)
	}

	if len(all) == 0 && len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	sort.Slice(all, func(i, j int) bool {
		return all[i].Date > all[j].Date
	})

	return all, nil
}

// GetArticleContent 获取文章正文HTML内容
// userID 用于识别请求用户，当文章来自 jwc 且需 VPN 代理时，使用该用户的 VPN 会话
func (s *NewsService) GetArticleContent(articleURL string, userID string) (*types.ArticleContent, error) {
	// jwc new-article.jsp 类型通知详情（学业/公告通知）优先走 VPN 代理
	if s.vpnClient != nil && strings.Contains(articleURL, "jwc.ahut.edu.cn/new-article.jsp") {
		content, err := s.getArticleViaVPN(articleURL, userID)
		if err == nil {
			return content, nil
		}
		// VPN 失败（未绑定或无有效会话），静默回退到直连
		common.SysLog(fmt.Sprintf("[News] VPN 获取文章失败，回退到直连: %v", err))
	}

	resp, err := s.client.R().Get(articleURL)
	if err != nil {
		return nil, fmt.Errorf("获取文章失败: %w", err)
	}

	return common.ParseArticleContent(resp.String(), articleURL)
}

// getArticleViaVPN 通过 VPN 代理获取 jwc 文章内容
func (s *NewsService) getArticleViaVPN(articleURL string, userID string) (*types.ArticleContent, error) {
	// 提取内部路径
	internalPath := strings.TrimPrefix(articleURL, "https://jwc.ahut.edu.cn")
	if internalPath == articleURL {
		internalPath = strings.TrimPrefix(articleURL, "http://jwc.ahut.edu.cn")
	}
	if !strings.HasPrefix(internalPath, "/") {
		internalPath = "/" + internalPath
	}

	// 从数据库获取 VPN 凭证
	sysUser, err := model.GetSysUserByUserID(context.Background(), userID, common.VpnCasSysCode)
	if err != nil {
		return nil, fmt.Errorf("未绑定 VPN 账号")
	}

	// 通过 ProxyRequest 一站式完成：登录检查 → Cookie同步 → URL转换 → 请求 → 过期重试
	body, err := s.vpnClient.ProxyRequest(context.Background(), "jwc", userID, sysUser.Username, sysUser.Password, "GET", internalPath, nil, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("通过 VPN 获取文章失败: %w", err)
	}

	return common.ParseArticleContent(string(body), articleURL)
}
