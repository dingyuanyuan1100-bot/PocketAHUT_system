package parser

import (
	"regexp"
	"strings"

	"github.com/domye/campus/internal/chaoxing/domain"
)

var (
	myWorkLiPattern = regexp.MustCompile(`(?s)<li[^>]*onclick="goTask\(this\);"[^>]*data="[^"]*"[^>]*>(.*?)</li>`)
	ariaLabelRe     = regexp.MustCompile(`aria-label="([^"]+)"`)
	pTitleRe        = regexp.MustCompile(`<p[^>]*>(.*?)</p>`)
	courseRe        = regexp.MustCompile(`《([^》]+)》`)
)

// ParseMyWork 从 my_work 页面 HTML 中提取作业信息。
// unfiltered=false 时仅返回状态为"未交"的作业。
func ParseMyWork(html []byte, unfiltered bool) []domain.CourseWork {
	s := string(html)
	items := myWorkLiPattern.FindAllStringSubmatch(s, -1)

	courseMap := make(map[string]*domain.CourseWork)
	for _, match := range items {
		if len(match) < 2 {
			continue
		}
		itemHTML := match[1]

		// 从 aria-label 提取结构化数据
		workName, workStatus, courseName := parseAriaLabel(itemHTML)

		// aria-label 解析失败时，从 HTML 结构提取
		if workName == "" {
			if pm := pTitleRe.FindStringSubmatch(itemHTML); pm != nil {
				workName = strings.TrimSpace(pm[1])
			}
		}
		if workStatus == "" {
			// 取第一个 <span aria-hidden="true"> 的文本作为状态
			if idx := strings.Index(itemHTML, `<span aria-hidden="true">`); idx >= 0 {
				start := idx + len(`<span aria-hidden="true">`)
				if end := strings.Index(itemHTML[start:], "</span>"); end >= 0 {
					workStatus = strings.TrimSpace(itemHTML[start : start+end])
				}
			}
		}
		if courseName == "" {
			if cm := courseRe.FindStringSubmatch(itemHTML); cm != nil {
				courseName = cm[1]
			}
		}

		if courseName == "" || workName == "" {
			continue
		}

		// unfiltered=false → 仅保留未提交
		if !unfiltered && workStatus != "未提交" && workStatus != "未交" {
			continue
		}

		if _, ok := courseMap[courseName]; !ok {
			courseMap[courseName] = &domain.CourseWork{Name: courseName}
		}
		courseMap[courseName].Works = append(courseMap[courseName].Works, domain.ChaoxingWork{
			WorkName:   workName,
			TimeLeft:   "", // stu-work 页面无截止时间
			WorkStatus: workStatus,
		})
	}

	result := make([]domain.CourseWork, 0, len(courseMap))
	for _, cw := range courseMap {
		result = append(result, *cw)
	}
	return result
}

// parseAriaLabel 从 aria-label 属性中解析作业信息。
// 格式: "作业名称{title}作业状态{status}所属课程{course}"
func parseAriaLabel(itemHTML string) (workName, workStatus, courseName string) {
	m := ariaLabelRe.FindStringSubmatch(itemHTML)
	if m == nil {
		return "", "", ""
	}
	label := m[1]

	// 提取作业名称
	if idx := strings.Index(label, "作业名称"); idx >= 0 {
		rest := label[idx+len("作业名称"):]
		if end := strings.Index(rest, "作业状态"); end >= 0 {
			workName = rest[:end]
		} else {
			workName = rest
		}
	}

	// 提取作业状态
	if idx := strings.Index(label, "作业状态"); idx >= 0 {
		rest := label[idx+len("作业状态"):]
		if end := strings.Index(rest, "所属课程"); end >= 0 {
			workStatus = rest[:end]
		} else {
			workStatus = rest
		}
	}

	// 提取所属课程
	if idx := strings.Index(label, "所属课程"); idx >= 0 {
		courseName = label[idx+len("所属课程"):]
	}

	return strings.TrimSpace(workName), strings.TrimSpace(workStatus), strings.TrimSpace(courseName)
}
