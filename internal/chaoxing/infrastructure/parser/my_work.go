package parser

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/internal/chaoxing/domain"
)

var (
	// courseRe 从作业项文本中提取《课程名》，纯文本格式非 HTML 结构，保留正则。
	courseRe = regexp.MustCompile(`《([^》]+)》`)
)

// ParseMyWork 从 my_work 页面 HTML 中提取作业信息。
// unfiltered=false 时仅返回状态为"未交"的作业。
func ParseMyWork(html []byte, unfiltered bool) []domain.CourseWork {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return nil
	}

	courseMap := make(map[string]*domain.CourseWork)
	doc.Find(`li[onclick]`).Each(func(_ int, sel *goquery.Selection) {
		if !isGoTaskItem(sel) {
			return
		}
		// 从 aria-label 提取结构化数据（原正则在 li 内部任意元素上搜索，故用 Find 而非 Attr）
		ariaLabel := sel.Find("[aria-label]").First().AttrOr("aria-label", "")
		workName, workStatus, courseName := parseAriaLabel(ariaLabel)

		// aria-label 解析失败时，从 HTML 结构提取
		if workName == "" {
			workName = strings.TrimSpace(sel.Find("p").First().Text())
		}
		if workStatus == "" {
			workStatus = strings.TrimSpace(sel.Find(`span[aria-hidden="true"]`).First().Text())
		}
		if courseName == "" {
			if cm := courseRe.FindStringSubmatch(sel.Text()); cm != nil {
				courseName = cm[1]
			}
		}

		if courseName == "" || workName == "" {
			return
		}

		// unfiltered=false → 仅保留未提交
		if !unfiltered && workStatus != "未提交" && workStatus != "未交" {
			return
		}

		if _, ok := courseMap[courseName]; !ok {
			courseMap[courseName] = &domain.CourseWork{Name: courseName}
		}
		courseMap[courseName].Works = append(courseMap[courseName].Works, domain.ChaoxingWork{
			WorkName:   workName,
			TimeLeft:   "", // stu-work 页面无截止时间
			WorkStatus: workStatus,
		})
	})

	result := make([]domain.CourseWork, 0, len(courseMap))
	for _, cw := range courseMap {
		result = append(result, *cw)
	}
	return result
}

// parseAriaLabel 从 aria-label 属性中解析作业信息。
// 格式: "作业名称{title}作业状态{status}所属课程{course}"
func parseAriaLabel(label string) (workName, workStatus, courseName string) {
	if label == "" {
		return "", "", ""
	}

	// 提取作业名称
	if _, after, ok := strings.Cut(label, "作业名称"); ok {
		if before, _, ok := strings.Cut(after, "作业状态"); ok {
			workName = before
		} else {
			workName = after
		}
	}

	// 提取作业状态
	if _, after, ok := strings.Cut(label, "作业状态"); ok {
		if before, _, ok := strings.Cut(after, "所属课程"); ok {
			workStatus = before
		} else {
			workStatus = after
		}
	}

	// 提取所属课程
	if _, after, ok := strings.Cut(label, "所属课程"); ok {
		courseName = after
	}

	return strings.TrimSpace(workName), strings.TrimSpace(workStatus), strings.TrimSpace(courseName)
}
