package common

import (
	"fmt"
	"os"
	"testing"
)

// TestExtractRealPDF 用真实 PDF 验证 ExtractPDFText + ParseRankingProof 链路
func TestExtractRealPDF(t *testing.T) {
	data, err := os.ReadFile("../../1.pdf")
	if err != nil {
		t.Skipf("跳过：找不到 1.pdf (%v)", err)
		return
	}

	text, err := ExtractPDFText(data)
	if err != nil {
		t.Fatalf("ExtractPDFText: %v", err)
	}

	fmt.Println("=== 提取的文本 ===")
	fmt.Println(text)

	r, err := ParseRankingProof(text)
	if err != nil {
		t.Fatalf("ParseRankingProof: %v", err)
	}

	fmt.Printf("\n→ MajorRank=%q, MajorTotal=%q, AvgScore=%q\n", r.MajorRank, r.MajorTotal, r.AvgScore)

	if r.MajorRank == "" || r.AvgScore == "" {
		t.Error("关键字段为空")
	}
}
