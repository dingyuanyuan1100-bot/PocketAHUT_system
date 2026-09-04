package parser

import (
	"bytes"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/domye/campus/internal/chaoxing/domain"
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
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return nil, err
	}

	// 暂无作业
	if doc.Find(".empty").Length() > 0 {
		return []domain.ChaoxingWork{}, nil
	}

	works := make([]domain.ChaoxingWork, 0)
	doc.Find(`li[onclick]`).Each(func(_ int, sel *goquery.Selection) {
		if !isGoTaskItem(sel) {
			return
		}
		taskRefID, _ := sel.Attr("data1")

		work := domain.ChaoxingWork{TaskRefID: taskRefID}
		work.WorkName = strings.TrimSpace(sel.Find("p").First().Text())
		work.WorkStatus = strings.TrimSpace(sel.Find("span").First().Text())

		// 过滤无效条目
		if work.WorkName == "" {
			return
		}
		works = append(works, work)
	})

	return works, nil
}

// isGoTaskItem 判断 li 的 onclick 是否为等价的 goTask(this) 调用。
// JavaScript 末尾分号和属性首尾空白不影响调用语义，不应成为 HTML parser 的结构契约。
func isGoTaskItem(sel *goquery.Selection) bool {
	onclick := strings.TrimSpace(sel.AttrOr("onclick", ""))
	onclick = strings.TrimSpace(strings.TrimSuffix(onclick, ";"))
	return onclick == "goTask(this)"
}
