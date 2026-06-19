package service

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/client"
	"github.com/domye/campus/env"
	"github.com/domye/campus/types"
	"github.com/go-resty/resty/v2"
)

const (
	jwcBaseURL     = "https://jwc.ahut.edu.cn"
	newsBaseURL    = "https://news.ahut.edu.cn"
	academicURL    = jwcBaseURL + "/index/xytz.htm"
	announceURL    = jwcBaseURL + "/index/fftz.htm"
	schoolNewsURL  = newsBaseURL + "/xyyw.htm"
)

// NewsType 新闻类别
type NewsType string

const (
	NewsAcademic     NewsType = "academic"     // 学业通知
	NewsAnnouncement NewsType = "announcement"  // 公告通知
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

	if proxyURL := env.ClientHTTPProxy(); proxyURL != "" {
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
		parseFn = parseAcademicNotifications
	case NewsAnnouncement:
		url = announceURL
		parseFn = parseAcademicNotifications // 通知和公告结构相同
	case NewsSchool:
		url = schoolNewsURL
		parseFn = parseSchoolNews
	default:
		return nil, fmt.Errorf("不支持的新闻类别: %s", newsType)
	}

	resp, err := s.client.R().Get(url)
	if err != nil {
		return nil, fmt.Errorf("获取新闻失败: %w", err)
	}

	return parseFn(resp.String())
}

// parseAcademicNotifications 解析学业通知/公告通知
func parseAcademicNotifications(html string) ([]types.NewsItem, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}

	var list []types.NewsItem
	doc.Find(".scienceYield ul li").Each(func(i int, s *goquery.Selection) {
		link := s.Find("a")
		if link.Length() == 0 {
			return
		}

		href, exists := link.Attr("href")
		if !exists {
			return
		}

		if strings.HasPrefix(href, "../") {
			href = jwcBaseURL + "/" + strings.TrimPrefix(href, "../")
		}

		title := normalizeText(link.Find("h3").Text())
		if title == "" {
			return
		}

		dateText := normalizeText(link.Find(".time").Text())
		dateText = strings.TrimPrefix(dateText, "图片")
		dateText = formatDate(dateText)

		content := normalizeText(link.Find("p").Not(".time").Text())

		list = append(list, types.NewsItem{
			Title:   title,
			Content: content,
			Date:    dateText,
			Url:     href,
		})
	})

	if list == nil {
		list = []types.NewsItem{}
	}
	return list, nil
}

// parseSchoolNews 解析学校要闻
func parseSchoolNews(html string) ([]types.NewsItem, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}

	var list []types.NewsItem
	doc.Find(".p2_left_ul li").Each(func(i int, s *goquery.Selection) {
		link := s.Find("a")
		if link.Length() == 0 {
			return
		}

		href, exists := link.Attr("href")
		if !exists {
			return
		}

		if strings.HasPrefix(href, "info/") {
			href = newsBaseURL + "/" + href
		}

		title := normalizeText(link.Find(".bt").Text())
		if title == "" {
			return
		}

		dateText := normalizeText(link.Find(".p2").Text())
		dateText = formatDate(dateText)

		content := normalizeText(link.Find(".zy").Text())

		list = append(list, types.NewsItem{
			Title:   title,
			Content: content,
			Date:    dateText,
			Url:     href,
		})
	})

	if list == nil {
		list = []types.NewsItem{}
	}
	return list, nil
}

// GetAllNews 获取全部类别新闻，按时间降序排列（公开内容，无需 VPN）
func (s *NewsService) GetAllNews() ([]types.NewsItem, error) {
	cats := []NewsType{NewsAcademic, NewsAnnouncement, NewsSchool}

	var all []types.NewsItem
	for _, cat := range cats {
		news, err := s.GetNews(cat)
		if err != nil {
			continue
		}
		all = append(all, news...)
	}

	// 按日期降序排序（最新的在前）
	sort.Slice(all, func(i, j int) bool {
		return all[i].Date > all[j].Date
	})

	if all == nil {
		all = []types.NewsItem{}
	}
	return all, nil
}

// GetArticleContent 获取文章正文HTML内容
// userID 用于识别请求用户，当文章来自 jwc 且需 VPN 代理时，使用该用户的 VPN 会话
func (s *NewsService) GetArticleContent(articleURL string, userID string) (*types.ArticleContent, error) {
	// jwc 文章走 VPN 代理（如果已配置 VPN 客户端）
	if s.vpnClient != nil && strings.Contains(articleURL, "jwc.ahut.edu.cn") {
		return s.getArticleViaVPN(articleURL, userID)
	}

	resp, err := s.client.R().Get(articleURL)
	if err != nil {
		return nil, fmt.Errorf("获取文章失败: %w", err)
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(resp.String()))
	if err != nil {
		return nil, fmt.Errorf("解析文章失败: %w", err)
	}

	// 确定基础URL，用于补全相对路径
	baseURL := getBaseURL(articleURL)

	// 尝试多种选择器定位正文区域（按优先级）
	selectors := []string{
		"#vsb_content",       // 通用高校CMS
		"[id^=vsb_content]",  // vsb_content_7 等带编号变体
		".v_news_content",
		"#content",
		".content",
		".article-content",
		".main-content",
		".text",
		"#Zoom",
	}

	var bodySelection *goquery.Selection
	for _, sel := range selectors {
		selection := doc.Find(sel)
		if selection.Length() > 0 {
			bodySelection = selection
			break
		}
	}

	if bodySelection == nil {
		return &types.ArticleContent{}, nil
	}

	// 补全正文中所有图片src为绝对路径
	bodySelection.Find("img").Each(func(i int, img *goquery.Selection) {
		src, exists := img.Attr("src")
		if !exists || src == "" {
			return
		}
		img.SetAttr("src", resolveURL(src, baseURL))
	})

	// 补全所有链接href
	bodySelection.Find("a").Each(func(i int, a *goquery.Selection) {
		href, exists := a.Attr("href")
		if !exists || href == "" {
			return
		}
		a.SetAttr("href", resolveURL(href, baseURL))
	})

	bodyHTML, err := bodySelection.Html()
	if err != nil {
		return nil, fmt.Errorf("获取正文HTML失败: %w", err)
	}

	// 取标题
	title := ""
	titleSel := doc.Find("title")
	if titleSel.Length() > 0 {
		title = normalizeText(titleSel.Text())
	}

	return &types.ArticleContent{
		Title:   title,
		Content: bodyHTML,
	}, nil
}

// getArticleViaVPN 通过指定用户的 VPN 代理获取 jwc 文章内容
func (s *NewsService) getArticleViaVPN(articleURL string, userID string) (*types.ArticleContent, error) {
	// 1. 保证该用户的 VPN 已登录（若未登录则尝试用该用户的绑定凭证自动补登）
	if err := s.vpnClient.EnsureLoggedIn(context.Background(), userID); err != nil {
		return nil, fmt.Errorf("VPN 未登录: %w", err)
	}

	// 2. 将 articleURL 转换为 VPN 代理 URL
	internalPath := strings.TrimPrefix(articleURL, "https://jwc.ahut.edu.cn")
	if internalPath == articleURL {
		internalPath = strings.TrimPrefix(articleURL, "http://jwc.ahut.edu.cn")
	}
	if !strings.HasPrefix(internalPath, "/") {
		internalPath = "/" + internalPath
	}

	vpnURL, err := s.vpnClient.BuildVPNURL("jwc", internalPath)
	if err != nil {
		return nil, fmt.Errorf("构建 VPN URL 失败: %w", err)
	}

	// 3. 使用 VpnGet（基于原生 http.Client，cookie 处理更可靠）
	fmt.Fprintf(os.Stderr, "[DIY] 开始 VpnGet, url=%s\n", vpnURL[:80])
	body, err := s.vpnClient.VpnGet(context.Background(), userID, vpnURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[DIY] VpnGet 失败: %s\n", err.Error())
		return nil, fmt.Errorf("通过 VPN 获取文章失败: %w", err)
	}
	fmt.Fprintf(os.Stderr, "[DIY] VpnGet 成功, body_len=%d\n", len(body))

	// 检查返回的是否是登录页
	if strings.Contains(string(body), `name="execution"`) && strings.Contains(string(body), `name="password"`) {
		fmt.Fprintf(os.Stderr, "[DIY] 返回了登录页\n")
		return nil, fmt.Errorf("VPN 会话过期，请重新登录")
	}

	html := string(body)

	// 5. 解析文章（与直接访问相同的解析逻辑）
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("解析文章失败: %w", err)
	}

	// 确定基础 URL，用于补全相对路径
	baseURL := getBaseURL(articleURL)

	// 尝试多种选择器定位正文区域
	selectors := []string{
		"#vsb_content",
		"[id^=vsb_content]",
		".v_news_content",
		"#content",
		".content",
		".article-content",
		".main-content",
		".text",
		"#Zoom",
	}

	var bodySelection *goquery.Selection
	for _, sel := range selectors {
		selection := doc.Find(sel)
		if selection.Length() > 0 {
			bodySelection = selection
			break
		}
	}

	if bodySelection == nil {
		return &types.ArticleContent{}, nil
	}

	// 补全图片 src 为绝对路径
	bodySelection.Find("img").Each(func(i int, img *goquery.Selection) {
		src, exists := img.Attr("src")
		if !exists || src == "" {
			return
		}
		img.SetAttr("src", resolveURL(src, baseURL))
	})

	// 补全链接 href
	bodySelection.Find("a").Each(func(i int, a *goquery.Selection) {
		href, exists := a.Attr("href")
		if !exists || href == "" {
			return
		}
		a.SetAttr("href", resolveURL(href, baseURL))
	})

	bodyHTML, err := bodySelection.Html()
	if err != nil {
		return nil, fmt.Errorf("获取正文HTML失败: %w", err)
	}

	title := ""
	titleSel := doc.Find("title")
	if titleSel.Length() > 0 {
		title = normalizeText(titleSel.Text())
	}

	return &types.ArticleContent{
		Title:   title,
		Content: bodyHTML,
	}, nil
}

// normalizeText 规范化文本（去除多余空白字符）
func normalizeText(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// 将连续的空白字符替换为单个空格
	re := regexp.MustCompile(`\s+`)
	return re.ReplaceAllString(s, " ")
}

// getBaseURL 从文章URL中提取基础URL（协议+域名）
func getBaseURL(rawURL string) string {
	// 简单提取协议和域名
	re := regexp.MustCompile(`^(https?://[^/]+)`)
	matches := re.FindStringSubmatch(rawURL)
	if len(matches) > 1 {
		return matches[1]
	}
	return rawURL
}

// resolveURL 将相对路径补全为绝对路径
func resolveURL(src, baseURL string) string {
	if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
		return src
	}
	if strings.HasPrefix(src, "/") {
		return baseURL + src
	}
	return baseURL + "/" + src
}

// formatDate 将日期从"2026年01月05日"格式转换为"2026-01-05"格式
func formatDate(dateStr string) string {
	re := regexp.MustCompile(`(\d{4})年(\d{1,2})月(\d{1,2})日`)
	matches := re.FindStringSubmatch(dateStr)
	if len(matches) == 4 {
		year := matches[1]
		month := matches[2]
		day := matches[3]
		if len(month) == 1 {
			month = "0" + month
		}
		if len(day) == 1 {
			day = "0" + day
		}
		return year + "-" + month + "-" + day
	}
	return dateStr
}
