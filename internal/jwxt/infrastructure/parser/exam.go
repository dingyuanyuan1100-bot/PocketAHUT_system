package parser

import (
	"bytes"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/internal/jwxt/domain"
)

// ParseExamScheduleBytes 解析考试安排 HTML bytes
// examType 为 CExamSchedule（正考）或 DExamSchedule（补考）
func ParseExamScheduleBytes(body []byte, examType domain.ExamScheduleType) ([]domain.JwxtExamScheduleResponse, error) {
	body = bytes.TrimSpace(body)
	if len(body) == 0 {
		return nil, nil
	}

	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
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
