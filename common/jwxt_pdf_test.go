package common

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseRankingProof(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		wantRank  string
		wantTotal string
		wantAvg   string
	}{
		{
			name: "标准格式：冒号分隔",
			text: `成绩排名证明

专业排名：56/95
平均学分绩：3.85
打印日期：2025-01-15`,
			wantRank:  "56",
			wantTotal: "95",
			wantAvg:   "3.85",
		},
		{
			name: "年级排名也归入",
			text: `成绩排名证明
年级排名：10/120
平均学分绩：4.0`,
			wantRank:  "10",
			wantTotal: "120",
			wantAvg:   "4.0",
		},
		{
			name: "空格在值中",
			text: `专业排名：3
平均学分绩：3.95`,
			wantRank:  "3",
			wantTotal: "",
			wantAvg:   "3.95",
		},
		{
			name: "仅排名无总人数",
			text: `专业排名：8
平均学分绩：3.5`,
			wantRank:  "8",
			wantTotal: "",
			wantAvg:   "3.5",
		},
		{
			name: "兜底逐行解析",
			text: `学号：2021001
专业总人数：95
姓名：张三
专业排名：56
平均学分绩：3.85`,
			wantRank:  "56",
			wantTotal: "95",
			wantAvg:   "3.85",
		},
		{
			name:     "空文本",
			text:     "",
			wantRank: "",
			wantTotal: "",
			wantAvg:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := ParseRankingProof(tt.text)
			// 空文本期望报错
			if tt.text == "" {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.wantRank, r.MajorRank, "major_rank mismatch")
			require.Equal(t, tt.wantTotal, r.MajorTotal, "major_total mismatch")
			require.Equal(t, tt.wantAvg, r.AvgScore, "avg_score mismatch")
		})
	}
}

func TestExtractPDFText_NotPDF(t *testing.T) {
	_, err := ExtractPDFText([]byte("not a pdf"))
	require.ErrorIs(t, err, ErrNotPDF)
}
