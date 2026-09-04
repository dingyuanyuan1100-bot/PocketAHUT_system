package parser

import (
	"bytes"
	"fmt"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/internal/jwxt/domain"
)

// ParserJwxtGradesBytes 解析成绩列表 HTML bytes（避免 []byte→string 全量拷贝）
func ParserJwxtGradesBytes(body []byte) ([]domain.JwxtGradeResponse, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	table := doc.Find("#dataList").First()
	if table.Length() == 0 {
		return nil, fmt.Errorf("未找到成绩列表")
	}

	var scoreList []domain.JwxtGradeResponse
	table.Find("tr:not(:first-child)").Each(func(i int, s *goquery.Selection) {
		td := s.Find("td")
		scoreTag := td.Eq(5).Find("a")
		score := domain.JwxtGradeResponse{
			SerialNumber: getText(td.Eq(0)),
			Term:         getText(td.Eq(1)),
			CourseCode:   getText(td.Eq(2)),
			CourseName:   getText(td.Eq(3)),
			GroupName:    getText(td.Eq(4)),
			Score:        getText(scoreTag),
			ScoreTag:     getText(td.Eq(6)),
			Credit:       getText(td.Eq(7)),
			TotalHours:   getText(td.Eq(8)),
			GPA:          getText(td.Eq(9)),
			RetakeTerm:   getText(td.Eq(10)),
			ExamMethod:   getText(td.Eq(11)),
			ExamType:     getText(td.Eq(12)),
			CourseAttr:   getText(td.Eq(13)),
			CourseNature: getText(td.Eq(14)),
			ElectiveType: getText(td.Eq(15)),
		}
		// 从 <a> 链接的 href 中提取成绩明细参数
		if href, exists := scoreTag.Attr("href"); exists {
			score.Xs0101id = extractQueryParam(href, "xs0101id")
			score.Jx0404id = extractQueryParam(href, "jx0404id")
			score.Cj0708id = extractQueryParam(href, "cj0708id")
		}
		// zcj 与 score 一致
		score.Zcj = score.Score
		scoreList = append(scoreList, score)
	})

	return scoreList, nil
}

// ParserJwxtGradeDetailBytes 解析成绩明细页 HTML bytes（避免 []byte→string 全量拷贝）
func ParserJwxtGradeDetailBytes(body []byte) (*domain.JwxtGradeDetailResponse, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	var detail domain.JwxtGradeDetailResponse

	// #dataList 的第二行 tr 包含所有数据列
	// 列顺序：序号 | 期末成绩 | 期末成绩比例 | 实验成绩 | 实验成绩比例 | 平时成绩 | 平时成绩比例 | 总成绩
	tr := doc.Find("#dataList tr").Eq(1)
	if tr.Length() == 0 {
		return nil, fmt.Errorf("未找到成绩明细数据")
	}

	tds := tr.Find("td")
	// 注意：第一列是序号，从 td.Eq(1) 开始是期末成绩
	detail.FinalExamScore = getText(tds.Eq(1))
	detail.FinalExamRatio = getText(tds.Eq(2))
	detail.LabScore = getText(tds.Eq(3))
	detail.LabRatio = getText(tds.Eq(4))
	detail.RegularScore = getText(tds.Eq(5))
	detail.RegularRatio = getText(tds.Eq(6))
	detail.TotalScore = getText(tds.Eq(7))

	return &detail, nil
}
