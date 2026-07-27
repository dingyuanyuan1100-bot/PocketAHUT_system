package parser

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/internal/jwxt/domain"
)

// ParseExamSchedule 解析考试安排 HTML
// examType 为 CExamSchedule（正考）或 DExamSchedule（补考）
func ParseExamSchedule(htmlStr string, examType domain.ExamScheduleType) ([]domain.JwxtExamScheduleResponse, error) {
	htmlStr = strings.TrimSpace(htmlStr)
	if htmlStr == "" {
		return nil, nil
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		return nil, err
	}

	var list []domain.JwxtExamScheduleResponse
	doc.Find("#dataList tr").Each(func(index int, tr *goquery.Selection) {
		if index == 0 {
			return
		}

		tds := tr.Find("td")
		if tds.Length() < 10 {
			return
		}

		var item domain.JwxtExamScheduleResponse
		switch examType {
		case domain.CExamSchedule:
			item = domain.JwxtExamScheduleResponse{
				CourseName: getText(tds.Eq(5)),
				Teacher:    getText(tds.Eq(6)),
				ExamTime:   getText(tds.Eq(7)),
				ExamRoom:   getText(tds.Eq(8)),
				SeatNum:    getText(tds.Eq(9)),
			}
		case domain.DExamSchedule:
			item = domain.JwxtExamScheduleResponse{
				CourseName: getText(tds.Eq(2)),
				Teacher:    getText(tds.Eq(6)),
				ExamTime:   getText(tds.Eq(8)),
				ExamRoom:   getText(tds.Eq(7)),
				SeatNum:    getText(tds.Eq(9)),
			}
		}
		list = append(list, item)
	})

	return list, nil
}
