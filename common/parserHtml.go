package common

import (
	"log"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/types"
)

func ParserJwxtGrades(htmlStr string) []types.JwxtGradeResponse {

	// 加载 HTML
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		log.Fatal(err)
	}

	var scoreList []types.JwxtGradeResponse

	// 解析表格 #dataList 下的每一行 tr（跳过表头 tr:first-child）
	doc.Find("#dataList tr:not(:first-child)").Each(func(i int, s *goquery.Selection) {
		td := s.Find("td") // 获取当前行所有 td

		score := types.JwxtGradeResponse{
			SerialNumber: getText(td.Eq(0)),           // 1.序号
			Term:         getText(td.Eq(1)),           // 2.开课学期
			CourseCode:   getText(td.Eq(2)),           // 3.课程编号
			CourseName:   getText(td.Eq(3)),           // 4.课程名称
			GroupName:    getText(td.Eq(4)),           // 5.分组名
			Score:        getText(td.Eq(5).Find("a")), // 6.成绩（取a标签）
			ScoreTag:     getText(td.Eq(6)),           // 7.成绩标识
			Credit:       getText(td.Eq(7)),           // 8.学分
			TotalHours:   getText(td.Eq(8)),           // 9.总学时
			GPA:          getText(td.Eq(9)),           // 10.绩点
			RetakeTerm:   getText(td.Eq(10)),          // 11.补重学期
			ExamMethod:   getText(td.Eq(11)),          // 12.考核方式
			ExamType:     getText(td.Eq(12)),          // 13.考试性质
			CourseAttr:   getText(td.Eq(13)),          // 14.课程属性
			CourseNature: getText(td.Eq(14)),          // 15.课程性质
			ElectiveType: getText(td.Eq(15)),          // 16.通选课类别
		}

		scoreList = append(scoreList, score)
	})

	return scoreList
}

// 封装：获取元素文本（自动去空格）
func getText(s *goquery.Selection) string {
	return strings.TrimSpace(s.Text())
}
