package service

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/config"
	"github.com/domye/campus/types"
	"github.com/go-resty/resty/v2"
)

const (
	libraryBaseURL = "http://libwx.ahut.edu.cn/m/weixin"
	searchPath     = "/wsearch.action"
	detailPath     = "/wdetail.action"

	libraryRequestTimeout = 10 * time.Second
	libraryUserAgent      = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Mobile Safari/537.36 MicroMessenger/8.0.38.2401(0x28002658)"
)

// 馆藏/可借 正则：馆藏(2) / 可借(2)
var availRe = regexp.MustCompile(`馆藏\((\d+)\)\s*/\s*可借\((\d+)\)`)

// totalRe 匹配 "共XX条结果"
var totalRe = regexp.MustCompile(`共(\d+)条结果`)

// LibraryService 图书馆检索服务
type LibraryService struct {
	client *resty.Client
}

// NewLibraryService 创建图书馆检索服务
func NewLibraryService() *LibraryService {
	client := resty.New().
		SetTimeout(libraryRequestTimeout).
		SetHeaders(map[string]string{
			"User-Agent": libraryUserAgent,
		})

	if proxyURL := config.ClientHTTPProxy(); proxyURL != "" {
		client.SetProxy(proxyURL)
	}

	return &LibraryService{client: client}
}

// SearchBooks 检索图书
//
//	keyword - 查询词
//	page    - 页码（从1开始）
func (s *LibraryService) SearchBooks(keyword string, page int) (*types.LibrarySearchResponse, error) {
	params := url.Values{}
	params.Set("q", keyword)
	params.Set("t", "any")
	if page < 1 {
		page = 1
	}
	params.Set("page", strconv.Itoa(page))

	searchURL := libraryBaseURL + searchPath + "?" + params.Encode()

	resp, err := s.client.R().Get(searchURL)
	if err != nil {
		return nil, fmt.Errorf("请求图书馆检索接口失败: %w", err)
	}

	html := string(resp.Body())
	return parseSearchResults(html, page)
}

// GetBookDetail 获取图书详情
//
//	id - 图书ID（如 0001028093）
func (s *LibraryService) GetBookDetail(id string) (*types.LibraryBookDetail, error) {
	detailURL := fmt.Sprintf("%s%s?id=%s", libraryBaseURL, detailPath, url.QueryEscape(id))

	resp, err := s.client.R().Get(detailURL)
	if err != nil {
		return nil, fmt.Errorf("请求图书馆详情接口失败: %w", err)
	}

	html := string(resp.Body())
	return parseBookDetail(html, id)
}

// parseSearchResults 解析检索结果HTML
func parseSearchResults(html string, page int) (*types.LibrarySearchResponse, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("解析检索结果HTML失败: %w", err)
	}

	result := &types.LibrarySearchResponse{
		Page:     page,
		PageSize: 10,
	}

	// 解析总条数
	panelHd := doc.Find(".weui_panel_hd").First()
	totalMatch := totalRe.FindStringSubmatch(panelHd.Text())
	if len(totalMatch) >= 2 {
		result.Total, _ = strconv.Atoi(totalMatch[1])
	}

	// 解析每本书
	doc.Find(".weui_media_box.weui_media_appmsg").Each(func(i int, s *goquery.Selection) {
		item := types.LibrarySearchResult{}

		// 超链接中的图书ID
		href, exists := s.Attr("href")
		if exists {
			// href 格式: /m/weixin/wdetail.action?id=0001028093
			if idIdx := strings.Index(href, "id="); idIdx >= 0 {
				item.ID = href[idIdx+3:]
			}
		}

		// 题名
		item.Title = strings.TrimSpace(s.Find(".weui_media_title").Text())

		// 描述行: "D261/H51陈晋主编/ 中国民主法制出版社 / 2025"
		desc := strings.TrimSpace(s.Find(".weui_media_desc").Text())
		parseDesc(desc, &item)

		// 馆藏/可借: "馆藏(2) / 可借(2)"
		availText := strings.TrimSpace(s.Find(".weui_media_info_meta").Text())
		availMatch := availRe.FindStringSubmatch(availText)
		if len(availMatch) >= 3 {
			item.TotalCount, _ = strconv.Atoi(availMatch[1])
			item.AvailCount, _ = strconv.Atoi(availMatch[2])
		}

		result.Results = append(result.Results, item)
	})

	if result.Results == nil {
		result.Results = []types.LibrarySearchResult{}
	}

	return result, nil
}

// parseDesc 解析描述行，提取索书号、作者、出版社、出版年
// 格式: "D261/H51陈晋主编/ 中国民主法制出版社 / 2025"
// parseDesc 解析描述行，提取索书号、作者、出版社、出版年
// 格式: "D261/H51陈晋主编/ 中国民主法制出版社 / 2025"
// 注意: 作者与出版社间用 "/ " 分隔（仅右空格），出版社与年份间用 " / " 分隔（双空格）
func parseDesc(desc string, item *types.LibrarySearchResult) {
	// 从右向左找最后一个 " / "（出版社/年份分隔），因为出版社名中不会出现 " / "
	yearSep := " / "
	lastIdx := strings.LastIndex(desc, yearSep)
	if lastIdx < 0 {
		return
	}
	item.PubYear = strings.TrimSpace(desc[lastIdx+len(yearSep):])

	// 前半部分: "D261/H51陈晋主编/ 中国民主法制出版社"
	// 作者与出版社用 "/ " 分隔（斜杠+空格，无前导空格）
	front := desc[:lastIdx]
	pubSep := "/ "
	if idx := strings.LastIndex(front, pubSep); idx >= 0 {
		item.Publisher = strings.TrimSpace(front[idx+len(pubSep):])
		front = front[:idx] // 剩余: "D261/H51陈晋主编"
	}

	// 提取索书号
	item.CallNo = extractCallNo(front)
	item.Author = strings.TrimSpace(strings.TrimPrefix(front, item.CallNo))
}

// callNoRe 匹配索书号前缀：形如 "D261/H51"、"B0/H112"、"A752/H247"、"I207.411/H42"
var callNoRe = regexp.MustCompile(`^[A-Z]\d+(?:\.\d+)?(?:/[A-Z]\d+(?:\.\d+)?)*(?:/[A-Z])?`)

func extractCallNo(s string) string {
	return callNoRe.FindString(s)
}

// parseBookDetail 解析图书详情HTML
func parseBookDetail(html, id string) (*types.LibraryBookDetail, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("解析图书详情HTML失败: %w", err)
	}

	detail := &types.LibraryBookDetail{
		ID:       id,
		Authors:  []string{},
		Holdings: []types.LibraryHolding{},
	}

	// 标题
	detail.Title = strings.TrimSpace(doc.Find(".weui_media_title").First().Text())

	// 作者 - 责任者下的链接
	doc.Find(".weui_media_desc a").Each(func(i int, s *goquery.Selection) {
		author := strings.TrimSpace(s.Text())
		if author != "" {
			detail.Authors = append(detail.Authors, author)
		}
	})

	// 出版信息和ISBN
	doc.Find(".weui_media_info_meta").Each(func(i int, s *goquery.Selection) {
		text := strings.TrimSpace(s.Text())
		if strings.HasPrefix(text, "出版信息：") {
			info := strings.TrimPrefix(text, "出版信息：")
			// 格式: "出版社 / 年份"
			parts := strings.Split(info, " / ")
			if len(parts) >= 1 {
				detail.Publisher = strings.TrimSpace(parts[0])
			}
			if len(parts) >= 2 {
				detail.PubYear = strings.TrimSpace(parts[1])
			}
		} else if strings.HasPrefix(text, "ISBN：") {
			detail.ISBN = strings.TrimPrefix(text, "ISBN：")
		}
	})

	// 馆藏信息 - 在"馆藏信息"标题后面
	doc.Find(".weui_panel").Each(func(i int, panel *goquery.Selection) {
		if strings.TrimSpace(panel.Find(".weui_panel_hd").Text()) != "馆藏信息" {
			return
		}
		panel.Find(".weui_media_box.weui_media_appmsg").Each(func(j int, s *goquery.Selection) {
			holding := types.LibraryHolding{}

			// 索书号
			holding.CallNo = strings.TrimSpace(s.Find(".weui_media_title").Text())

			// 馆藏地: "本部 — 本部社科图书第一借阅室"
			holding.Location = strings.TrimSpace(s.Find(".weui_media_desc").Text())

			// 馆藏/可借: "馆藏(1) / 可借(1)"
			availText := strings.TrimSpace(s.Find(".weui_media_info_meta").Text())
			availMatch := availRe.FindStringSubmatch(availText)
			if len(availMatch) >= 3 {
				holding.Total, _ = strconv.Atoi(availMatch[1])
				holding.Available, _ = strconv.Atoi(availMatch[2])
			}

			detail.Holdings = append(detail.Holdings, holding)
		})
	})

	return detail, nil
}
