package application

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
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

var availRe = regexp.MustCompile(`馆藏\((\d+)\)\s*/\s*可借\((\d+)\)`)
var totalRe = regexp.MustCompile(`共(\d+)条结果`)
var callNoRe = regexp.MustCompile(`^[A-Z]\d+(?:\.\d+)?(?:/[A-Z]\d+(?:\.\d+)?)*(?:/[A-Z])?`)

// Service 图书馆检索服务
type Service struct {
	client *resty.Client
}

// NewService 创建图书馆检索服务
func NewService() *Service {
	client := resty.New().
		SetTimeout(requestTimeout).
		SetHeaders(map[string]string{"User-Agent": userAgent})
	httputil.SetProxyFromEnv(client)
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
		return nil, fmt.Errorf("请求图书馆检索接口失败: %w", err)
	}

	return parseSearchResults(string(resp.Body()), page)
}

// GetBookDetail 获取图书详情
func (s *Service) GetBookDetail(id string) (*BookDetail, error) {
	detailURL := fmt.Sprintf("%s%s?id=%s", baseURL, detailURI, url.QueryEscape(id))
	resp, err := s.client.R().Get(detailURL)
	if err != nil {
		return nil, fmt.Errorf("请求图书馆详情接口失败: %w", err)
	}

	return parseBookDetail(string(resp.Body()), id)
}

func parseSearchResults(html string, page int) (*SearchResponse, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("解析检索结果HTML失败: %w", err)
	}

	result := &SearchResponse{Page: page, PageSize: 10}

	panelHd := doc.Find(".weui_panel_hd").First()
	totalMatch := totalRe.FindStringSubmatch(panelHd.Text())
	if len(totalMatch) >= 2 {
		result.Total, _ = strconv.Atoi(totalMatch[1])
	}

	doc.Find(".weui_media_box.weui_media_appmsg").Each(func(i int, s *goquery.Selection) {
		item := SearchResult{}
		if href, exists := s.Attr("href"); exists {
			if idIdx := strings.Index(href, "id="); idIdx >= 0 {
				item.ID = href[idIdx+3:]
			}
		}
		item.Title = strings.TrimSpace(s.Find(".weui_media_title").Text())
		desc := strings.TrimSpace(s.Find(".weui_media_desc").Text())
		parseDesc(desc, &item)

		availText := strings.TrimSpace(s.Find(".weui_media_info_meta").Text())
		availMatch := availRe.FindStringSubmatch(availText)
		if len(availMatch) >= 3 {
			item.TotalCount, _ = strconv.Atoi(availMatch[1])
			item.AvailCount, _ = strconv.Atoi(availMatch[2])
		}
		result.Results = append(result.Results, item)
	})

	if result.Results == nil {
		result.Results = []SearchResult{}
	}
	return result, nil
}

func parseDesc(desc string, item *SearchResult) {
	yearSep := " / "
	lastIdx := strings.LastIndex(desc, yearSep)
	if lastIdx < 0 {
		return
	}
	item.PubYear = strings.TrimSpace(desc[lastIdx+len(yearSep):])

	front := desc[:lastIdx]
	pubSep := "/ "
	if idx := strings.LastIndex(front, pubSep); idx >= 0 {
		item.Publisher = strings.TrimSpace(front[idx+len(pubSep):])
		front = front[:idx]
	}

	item.CallNo = extractCallNo(front)
	item.Author = strings.TrimSpace(strings.TrimPrefix(front, item.CallNo))
}

func extractCallNo(s string) string {
	return callNoRe.FindString(s)
}

func parseBookDetail(html, id string) (*BookDetail, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("解析图书详情HTML失败: %w", err)
	}

	detail := &BookDetail{
		ID:       id,
		Authors:  []string{},
		Holdings: []Holding{},
	}

	detail.Title = strings.TrimSpace(doc.Find(".weui_media_title").First().Text())

	doc.Find(".weui_media_desc a").Each(func(i int, s *goquery.Selection) {
		if author := strings.TrimSpace(s.Text()); author != "" {
			detail.Authors = append(detail.Authors, author)
		}
	})

	doc.Find(".weui_media_info_meta").Each(func(i int, s *goquery.Selection) {
		text := strings.TrimSpace(s.Text())
		if strings.HasPrefix(text, "出版信息：") {
			info := strings.TrimPrefix(text, "出版信息：")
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

	doc.Find(".weui_panel").Each(func(i int, panel *goquery.Selection) {
		if strings.TrimSpace(panel.Find(".weui_panel_hd").Text()) != "馆藏信息" {
			return
		}
		panel.Find(".weui_media_box.weui_media_appmsg").Each(func(j int, s *goquery.Selection) {
			holding := Holding{
				CallNo:   strings.TrimSpace(s.Find(".weui_media_title").Text()),
				Location: strings.TrimSpace(s.Find(".weui_media_desc").Text()),
			}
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
