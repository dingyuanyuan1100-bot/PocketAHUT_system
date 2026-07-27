package parser

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/internal/jwxt/domain"
)

// ParseJwxtTextbooks 解析教材确认页 HTML
// 列顺序：课程编号 | 课程名称 | ISBN书号 | 教材名称 | 版次 | 出版社 | 备注 | 上课教师 | 上课院系 | 征订状态
func ParseJwxtTextbooks(htmlStr string) ([]domain.JwxtTextbookItem, error) {
	htmlStr = strings.TrimSpace(htmlStr)
	if htmlStr == "" {
		return nil, nil
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		return nil, err
	}

	var items []domain.JwxtTextbookItem
	doc.Find("table.Nsb_table tr").Each(func(index int, tr *goquery.Selection) {
		if index == 0 {
			return // 跳过表头
		}
		tds := tr.Find("td")
		if tds.Length() < 11 {
			return
		}
		items = append(items, domain.JwxtTextbookItem{
			CourseName:   getText(tds.Eq(1)),
			ISBN:         getText(tds.Eq(2)),
			TextbookName: getText(tds.Eq(3)),
			Edition:      getText(tds.Eq(4)),
			Publisher:    getText(tds.Eq(5)),
			Remark:       getText(tds.Eq(6)),
			Teacher:      getText(tds.Eq(7)),
			OrderStatus:  getText(tds.Eq(9)),
		})
	})

	return items, nil
}
