package parser

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/internal/news/domain"
)

// 包级编译复用，避免每次调用重新编译
var (
	whitespaceRe = regexp.MustCompile(`\s+`)
	dateRe       = regexp.MustCompile(`(\d{4})年(\d{1,2})月(\d{1,2})日`)
	baseURLRe    = regexp.MustCompile(`^(https?://[^/]+)`)
)

// ParseAcademicNotifications 解析学业通知/公告通知 HTML bytes
func ParseAcademicNotifications(body []byte, baseURL string) ([]domain.NewsItem, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	var list []domain.NewsItem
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
			href = baseURL + "/" + strings.TrimPrefix(href, "../")
		}

		title := normalizeText(link.Find("h3").Text())
		if title == "" {
			return
		}

		dateText := normalizeText(link.Find(".time").Text())
		dateText = strings.TrimPrefix(dateText, "图片")
		dateText = formatDate(dateText)

		content := normalizeText(link.Find("p").Not(".time").Text())

		list = append(list, domain.NewsItem{
			Title:   title,
			Content: content,
			Date:    dateText,
			Url:     href,
		})
	})

	if list == nil {
		list = []domain.NewsItem{}
	}
	return list, nil
}

// ParseSchoolNews 解析学校要闻 HTML bytes
func ParseSchoolNews(body []byte, baseURL string) ([]domain.NewsItem, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	var list []domain.NewsItem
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
			href = baseURL + "/" + href
		}

		title := normalizeText(link.Find(".bt").Text())
		if title == "" {
			return
		}

		dateText := normalizeText(link.Find(".p2").Text())
		dateText = formatDate(dateText)

		content := normalizeText(link.Find(".zy").Text())

		list = append(list, domain.NewsItem{
			Title:   title,
			Content: content,
			Date:    dateText,
			Url:     href,
		})
	})

	if list == nil {
		list = []domain.NewsItem{}
	}
	return list, nil
}

// ParseArticleContent 解析文章正文 HTML bytes，补全图片和链接为绝对路径，提取标题
func ParseArticleContent(body []byte, articleURL string) (*domain.ArticleContent, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("解析文章失败: %w", err)
	}

	baseURL := getBaseURL(articleURL)

	// 尝试多种选择器定位正文区域（按优先级）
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
		return &domain.ArticleContent{}, nil
	}

	// 补全正文中所有图片 src 为绝对路径
	bodySelection.Find("img").Each(func(i int, img *goquery.Selection) {
		src, exists := img.Attr("src")
		if !exists || src == "" {
			return
		}
		img.SetAttr("src", resolveURL(src, baseURL))
	})

	// 补全所有链接 href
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

	return &domain.ArticleContent{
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
	return whitespaceRe.ReplaceAllString(s, " ")
}

// getBaseURL 从文章URL中提取基础URL（协议+域名）
func getBaseURL(rawURL string) string {
	matches := baseURLRe.FindStringSubmatch(rawURL)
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
	matches := dateRe.FindStringSubmatch(dateStr)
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
