package parser

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/domye/campus/internal/jwxt/domain"
	"github.com/ledongthuc/pdf"
)

// ErrNotPDF Body 不是有效的 PDF 文件
var ErrNotPDF = fmt.Errorf("响应不是 PDF 文件")

// ExtractPDFText 从 PDF 字节流提取纯文本，使用库内置的 GetPlainText 处理字体映射和位置排序。
func ExtractPDFText(data []byte) (string, error) {
	if len(data) < 5 || string(data[:5]) != "%PDF-" {
		return "", ErrNotPDF
	}

	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("pdf reader: %w", err)
	}

	plainReader, err := r.GetPlainText()
	if err != nil {
		return "", fmt.Errorf("pdf text: %w", err)
	}

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(plainReader); err != nil {
		return "", fmt.Errorf("pdf read: %w", err)
	}

	text := buf.String()
	if text == "" {
		return "", fmt.Errorf("PDF 无文本内容（可能是扫描件）")
	}
	return text, nil
}

// rankingRe 匹配排名证明中的关键字段，包级编译复用
var (
	rankingRe  = regexp.MustCompile(`(?:专业|年级)排名\s*[：:]\s*(\S+)`)
	avgScoreRe = regexp.MustCompile(`平均学分绩[点]?\s*[：:]\s*([\d.]+)`)
)

// ParseRankingProof 从 PDF 纯文本中提取专业排名和平均学分绩。
func ParseRankingProof(text string) (*domain.JwxtRankingProofResponse, error) {
	oneLine := strings.ReplaceAll(text, "\n", " ")

	r := &domain.JwxtRankingProofResponse{}

	if m := rankingRe.FindStringSubmatch(oneLine); len(m) > 1 {
		r.MajorRank = strings.TrimSpace(m[1])
	}
	if m := avgScoreRe.FindStringSubmatch(oneLine); len(m) > 1 {
		r.AvgScore = strings.TrimSpace(m[1])
	}

	// 拆分 "56/95" 格式的排名
	if r.MajorRank != "" {
		parts := strings.SplitN(r.MajorRank, "/", 2)
		if len(parts) == 2 {
			r.MajorRank = parts[0]
			r.MajorTotal = parts[1]
		}
	}

	// 正则未命中时兜底解析（总人数通常在兜底行中）
	if r.MajorRank == "" || r.MajorTotal == "" || r.AvgScore == "" {
		fallbackParseRanking(text, r)
	}

	if r.MajorRank == "" && r.AvgScore == "" {
		return r, fmt.Errorf("无法识别排名证明中的关键字段，原始文本：%s", text[:min(len(text), 200)])
	}

	return r, nil
}

// fallbackParseRanking 兜底解析：逐行按 "：" 或 ":" 分割键值对，补充正则未命中的字段
func fallbackParseRanking(text string, r *domain.JwxtRankingProofResponse) {
	for _, line := range strings.Split(text, "\n") {
		key, val, ok := splitRankingLine(line)
		if !ok {
			continue
		}
		fillRankingField(r, key, val)
	}
}

// splitRankingLine 按中文/英文冒号把一行拆成键值对；空行或无分隔符时返回 ok=false。
func splitRankingLine(line string) (key, val string, ok bool) {
	line = strings.TrimSpace(line)
	if line == "" {
		return "", "", false
	}

	sepLen := len("：")
	idx := strings.Index(line, "：")
	if idx < 0 {
		sepLen = 1
		idx = strings.Index(line, ":")
	}
	if idx < 0 {
		return "", "", false
	}
	return strings.TrimSpace(line[:idx]), strings.TrimSpace(line[idx+sepLen:]), true
}

// fillRankingField 把键值对补充到尚未填充的字段（正则未命中时的兜底）。
func fillRankingField(r *domain.JwxtRankingProofResponse, key, val string) {
	switch {
	case r.MajorRank == "" && strings.Contains(key, "排名"):
		r.MajorRank = val
	case r.MajorTotal == "" && (strings.Contains(key, "人数") || strings.Contains(key, "总人")):
		r.MajorTotal = val
	case r.AvgScore == "" && (strings.Contains(key, "绩") || strings.Contains(key, "GPA")):
		r.AvgScore = val
	}
}
