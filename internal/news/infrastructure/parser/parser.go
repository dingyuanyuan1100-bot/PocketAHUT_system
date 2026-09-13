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
			URL:     href,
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
			URL:     href,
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

	bodySelection := findArticleBody(doc)
	if bodySelection == nil {
		return &domain.ArticleContent{}, nil
	}

	// 补全正文中的图片 src 与链接 href 为绝对路径
	absolutizeAttr(bodySelection, "img", "src", baseURL)
	absolutizeAttr(bodySelection, "a", "href", baseURL)

	bodyHTML, err := bodySelection.Html()
	if err != nil {
		return nil, fmt.Errorf("获取正文HTML失败: %w", err)
	}

	return &domain.ArticleContent{
		Title:   findTitle(doc),
		Content: bodyHTML,
	}, nil
}

// articleBodySelectors 正文区域的候选选择器，按优先级从精确到宽松排列。
var articleBodySelectors = []string{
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

// findArticleBody 按优先级尝试候选选择器，返回首个非空命中；全空返回 nil。
func findArticleBody(doc *goquery.Document) *goquery.Selection {
	for _, sel := range articleBodySelectors {
		if selection := doc.Find(sel); selection.Length() > 0 {
			return selection
		}
	}
	return nil
}

// absolutizeAttr 把 selection 内所有 tag 元素的 attr 由相对路径补全为绝对路径。
func absolutizeAttr(selection *goquery.Selection, tag, attr, baseURL string) {
	selection.Find(tag).Each(func(_ int, node *goquery.Selection) {
		value, exists := node.Attr(attr)
		if !exists || value == "" {
			return
		}
		node.SetAttr(attr, resolveURL(value, baseURL))
	})
}

// findTitle 提取文档 <title> 并规范化文本；缺失时返回空串。
func findTitle(doc *goquery.Document) string {
	titleSel := doc.Find("title")
	if titleSel.Length() == 0 {
		return ""
	}
	return normalizeText(titleSel.Text())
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
