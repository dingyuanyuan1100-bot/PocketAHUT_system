package parser

import (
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
//
// 设计原因：用 goquery 按 onclick 定位作业 li，替代正则提取 li 内部 HTML 片段再二次正则。
func ParseTaskList(html []byte) ([]domain.ChaoxingWork, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(html)))
	if err != nil {
		return nil, err
	}

	// 暂无作业
	if doc.Find(".empty").Length() > 0 {
		return []domain.ChaoxingWork{}, nil
	}

	works := make([]domain.ChaoxingWork, 0)
	doc.Find(`li[onclick="goTask(this);"]`).Each(func(_ int, sel *goquery.Selection) {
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
