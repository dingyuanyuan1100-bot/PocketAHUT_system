package parser

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/internal/library/domain"
)

var availRe = regexp.MustCompile(`馆藏\((\d+)\)\s*/\s*可借\((\d+)\)`)
var totalRe = regexp.MustCompile(`共(\d+)条结果`)
var callNoRe = regexp.MustCompile(`^[A-Z]{1,3}\d+(?:\.\d+)?(?:/[A-Z]{1,3}\d+(?:\.\d+)?)*(?:/[A-Z]{1,3})?`)

// ParseSearchResults 解析图书检索结果 HTML。
func ParseSearchResults(html string, page int) (*domain.SearchResponse, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("解析检索结果HTML失败: %w", err)
	}

	result := &domain.SearchResponse{Page: page, PageSize: 10}

	panelHd := doc.Find(".weui_panel_hd").First()
	totalMatch := totalRe.FindStringSubmatch(panelHd.Text())
	if len(totalMatch) >= 2 {
		result.Total, _ = strconv.Atoi(totalMatch[1])
	}

	items := doc.Find(".weui_media_box.weui_media_appmsg")
	if items.Length() == 0 && len(totalMatch) < 2 {
		return nil, fmt.Errorf("未找到图书检索结果结构")
	}

	items.Each(func(i int, s *goquery.Selection) {
		item := domain.SearchResult{}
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
		result.Results = []domain.SearchResult{}
	}
	return result, nil
}

func parseDesc(desc string, item *domain.SearchResult) {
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

// ParseBookDetail 解析图书详情 HTML。
func ParseBookDetail(html, id string) (*domain.BookDetail, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("解析图书详情HTML失败: %w", err)
	}

	detail := &domain.BookDetail{
		ID:       id,
		Authors:  []string{},
		Holdings: []domain.Holding{},
	}

	detail.Title = strings.TrimSpace(doc.Find(".weui_media_title").First().Text())
	if detail.Title == "" {
		return nil, fmt.Errorf("未找到图书详情")
	}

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
			holding := domain.Holding{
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
