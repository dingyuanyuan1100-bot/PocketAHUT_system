package common

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/domye/campus/types"
	"github.com/ledongthuc/pdf"
)

// ErrNotPDF Body 不是有效的 PDF 文件
var ErrNotPDF = fmt.Errorf("响应不是 PDF 文件")

// textItem PDF 文本片段，含位置信息
type textItem struct {
	y     float64
	x     float64
	value string
}

// ExtractPDFText 从 PDF 字节流提取纯文本。按 Y 坐标从上到下、X 从左到右排序后拼接。
func ExtractPDFText(data []byte) (string, error) {
	if len(data) < 5 || string(data[:5]) != "%PDF-" {
		return "", ErrNotPDF
	}

	reader := bytes.NewReader(data)
	r, err := pdf.NewReader(reader, int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("pdf reader: %w", err)
	}

	var allLines []string
	for i := 1; i <= r.NumPage(); i++ {
		page := r.Page(i)
		if page.V.IsNull() {
			continue
		}
		content := page.Content()
		if len(content.Text) == 0 {
			continue
		}

		items := make([]textItem, 0, len(content.Text))
		for _, t := range content.Text {
			items = append(items, textItem{y: t.Y, x: t.X, value: t.S})
		}

		sortTextItems(items)

		// 同行合并：Y 差值 < 3 视为同一行
		var currentLine float64
		var lineBuf strings.Builder
		for _, item := range items {
			if currentLine == 0 {
				currentLine = item.y
				lineBuf.Reset()
				lineBuf.WriteString(item.value)
				continue
			}
			if abs(item.y-currentLine) < 3 {
				// 同一行，拼接（中文词间无空格）
				lineBuf.WriteString(item.value)
			} else {
				// 新行
				allLines = append(allLines, lineBuf.String())
				currentLine = item.y
				lineBuf.Reset()
				lineBuf.WriteString(item.value)
			}
		}
		allLines = append(allLines, lineBuf.String())
	}

	if len(allLines) == 0 {
		return "", fmt.Errorf("PDF 无文本内容（可能是扫描件）")
	}
	return strings.Join(allLines, "\n"), nil
}

// sortTextItems 稳定排序：Y 降序 → X 升序
func sortTextItems(items []textItem) {
	n := len(items)
	for i := 0; i < n-1; i++ {
		for j := i + 1; j < n; j++ {
			swap := false
			if items[i].y < items[j].y {
				swap = true
			} else if items[i].y == items[j].y && items[i].x > items[j].x {
				swap = true
			}
			if swap {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}

// ParseRankingProof 从 PDF 纯文本中提取专业排名和平均学分绩。
// 支持的文本格式：以中文冒号或空格分隔的键值对，如 "专业排名：3"、"平均学分绩：3.85"。
func ParseRankingProof(text string) (*types.JwxtRankingProofResponse, error) {
	lines := strings.Split(text, "\n")
	full := strings.Join(lines, " ")

	r := &types.JwxtRankingProofResponse{}

	// 1. 专业排名（年级排名也归入）
	if v := matchField(full, `(?:专业|年级)排名\s*[：:]\s*(\S+)`); v != "" {
		r.MajorRank = v
	}
	// 2. 平均学分绩
	if v := matchField(full, `平均学分绩[点]?\s*[：:]\s*([\d.]+)`); v != "" {
		r.AvgScore = v
	}

	// 兜底：逐行按冒号分割（始终运行补充缺失字段）
	fallbackParseRanking(lines, r)

	// 拆分 "56/95" 格式的排名
	if r.MajorRank != "" {
		parts := strings.SplitN(r.MajorRank, "/", 2)
		if len(parts) == 2 {
			r.MajorRank = parts[0]
			if r.MajorTotal == "" {
				r.MajorTotal = parts[1]
			}
		}
	}

	if r.MajorRank == "" && r.AvgScore == "" {
		return r, fmt.Errorf("无法识别排名证明中的关键字段，原始文本：%s", text[:min(len(text), 200)])
	}

	return r, nil
}

// matchField 用正则匹配第一个捕获组
func matchField(text, pattern string) string {
	re := regexp.MustCompile(pattern)
	if m := re.FindStringSubmatch(text); len(m) > 1 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

// fallbackParseRanking 兜底解析：逐行按 "：" 或 ":" 分割键值对
func fallbackParseRanking(lines []string, r *types.JwxtRankingProofResponse) {
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		sep := "："
		idx := strings.Index(line, sep)
		if idx < 0 {
			sep = ":"
			idx = strings.Index(line, sep)
		}
		if idx < 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+len(sep):])

		switch {
		case strings.Contains(key, "排名"):
			if r.MajorRank == "" {
				r.MajorRank = val
			}
		case strings.Contains(key, "人数") || strings.Contains(key, "总人"):
			if r.MajorTotal == "" {
				r.MajorTotal = val
			}
		case strings.Contains(key, "绩") || strings.Contains(key, "GPA"):
			if r.AvgScore == "" {
				r.AvgScore = val
			}
		}
	}
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
