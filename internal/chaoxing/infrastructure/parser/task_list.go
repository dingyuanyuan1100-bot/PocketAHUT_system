package parser

import (
	"regexp"
	"strings"

	"github.com/domye/campus/internal/chaoxing/domain"
)

var (
	// task-list 页面 <li> 块：data1 为 taskrefId
	taskLiPattern = regexp.MustCompile(`(?s)<li[^>]*onclick="goTask\(this\);"[^>]*data="[^"]*"[^>]*data1="([^"]*)"[^>]*>(.*?)</li>`)
	taskPRe       = regexp.MustCompile(`<p[^>]*>(.*?)</p>`)
	taskStatusRe  = regexp.MustCompile(`<span[^>]*>(.*?)</span>`)
	// 暂无作业
	taskEmptyRe = regexp.MustCompile(`class="empty"`)
)

// ParseTaskList 解析 task-list 页面 HTML，返回课程作业列表。
// 页面结构：
//
//	<li onclick="goTask(this);" data="..." data1="53952991">
//	    <div role="text">
//	        <p>第六章 客观选择题</p>
//	        <span>未交</span>
//	    </div>
//	</li>
func ParseTaskList(html []byte) ([]domain.ChaoxingWork, error) {
	s := string(html)

	// 无作业
	if taskEmptyRe.MatchString(s) {
		return []domain.ChaoxingWork{}, nil
	}

	matches := taskLiPattern.FindAllStringSubmatch(s, -1)
	works := make([]domain.ChaoxingWork, 0, len(matches))
	for _, m := range matches {
		taskRefID := m[1]
		inner := m[2]

		work := domain.ChaoxingWork{TaskRefID: taskRefID}

		if pm := taskPRe.FindStringSubmatch(inner); pm != nil {
			work.WorkName = strings.TrimSpace(pm[1])
		}
		if sm := taskStatusRe.FindStringSubmatch(inner); sm != nil {
			work.WorkStatus = strings.TrimSpace(sm[1])
		}

		// 过滤无效条目
		if work.WorkName == "" {
			continue
		}
		works = append(works, work)
	}

	return works, nil
}
