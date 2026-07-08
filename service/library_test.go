package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const testSearchHTML = `<div class="bd">
	<div class="weui_panel">
		<div class="weui_panel_hd">共2291条结果</div>
		<div class="weui_panel_bd">
			<a href="/m/weixin/wdetail.action?id=0001028093" class="weui_media_box weui_media_appmsg">
				<div class="weui_media_hd book">
					<img class="weui_media_appmsg_thumb" src="/m/mopac/inner/images/no-book.jpg">
				</div>
				<div class="weui_media_bd">
					<h4 class="weui_media_title">大河奔流:中国共产党人的精神故事</h4>
					<p class="weui_media_desc">D261/H51陈晋主编/ 中国民主法制出版社 / 2025</p>
					<ul class="weui_media_info">
						<li class="weui_media_info_meta">馆藏(2) / 可借(2)</li>
					</ul>
				</div>
				<div class="weui_media_ft"></div>
			</a>
			<a href="/m/weixin/wdetail.action?id=0001028685" class="weui_media_box weui_media_appmsg">
				<div class="weui_media_hd book">
					<img class="weui_media_appmsg_thumb" src="/m/mopac/inner/images/no-book.jpg">
				</div>
				<div class="weui_media_bd">
					<h4 class="weui_media_title">简易哲学纲要</h4>
					<p class="weui_media_desc">B0/H112蔡元培著/ 辽宁教育出版社 / 2025</p>
					<ul class="weui_media_info">
						<li class="weui_media_info_meta">馆藏(2) / 可借(2)</li>
					</ul>
				</div>
				<div class="weui_media_ft"></div>
			</a>
			<a href="/m/weixin/wdetail.action?id=0001031966" class="weui_media_box weui_media_appmsg">
				<div class="weui_media_hd book">
					<img class="weui_media_appmsg_thumb" src="/m/mopac/inner/images/no-book.jpg">
				</div>
				<div class="weui_media_bd">
					<h4 class="weui_media_title">时代问答:从这里读懂中国</h4>
					<p class="weui_media_desc">D610/H80主编陈晋, 沈壮海/ 高等教育出版社 / 2025</p>
					<ul class="weui_media_info">
						<li class="weui_media_info_meta">馆藏(2) / 可借(2)</li>
					</ul>
				</div>
				<div class="weui_media_ft"></div>
			</a>
		</div>
	</div>
</div>
<div class="weui_btn_area">
	<div class="left">
		<button onclick="previous('/m/weixin/wsearch.action?q=毛泽东&amp;t=any&amp;page=2','3')" class="weui_btn weui_btn_mini weui_btn_plain_default">上一页</button>
	</div>
	<div class="right">
		<button onclick="next('/m/weixin/wsearch.action?q=毛泽东&amp;t=any&amp;page=4','3','230')" class="weui_btn weui_btn_mini weui_btn_plain_default">下一页</button>
	</div>
	<div class="center">3/230</div>
</div>`

const testDetailHTML = `<div class="bd">
	<div class="weui_panel weui_panel_access">
		<div class="weui_panel_bd">
			<div class="weui_media_box weui_media_appmsg">
				<div class="weui_media_hd book">
					<img class="weui_media_appmsg_thumb" src="/m/mopac/inner/images/no-book.jpg">
				</div>
				<div class="weui_media_bd">
					<h4 class="weui_media_title">大河奔流:中国共产党人的精神故事</h4>
					<p class="weui_media_desc">
						<strong>责任者：</strong>
						<a href="/m/weixin/wsearch.action?q=陈晋&amp;t=03">陈晋</a>&nbsp;
					</p>
					<ul class="weui_media_info">
						<li class="weui_media_info_meta"><strong>出版信息：</strong>中国民主法制出版社 / 2025</li>
						<li class="weui_media_info_meta"><strong>ISBN：</strong>978-7-5162-3837-0</li>
					</ul>
				</div>
			</div>
		</div>
	</div>
	<div class="weui_panel">
		<div class="weui_panel_hd">馆藏信息</div>
		<div class="weui_panel_bd">
			<div class="weui_media_box weui_media_appmsg">
				<div class="weui_media_bd">
					<h4 class="weui_media_title">D261/H51 </h4>
					<p class="weui_media_desc">本部 — 本部社科图书第一借阅室</p>
					<ul class="weui_media_info">
						<li class="weui_media_info_meta">馆藏(1) / 可借(1) </li>
					</ul>
				</div>
			</div>
			<div class="weui_media_box weui_media_appmsg">
				<div class="weui_media_bd">
					<h4 class="weui_media_title">D261/H51 </h4>
					<p class="weui_media_desc">东区 — 东区社科图书第一借阅室</p>
					<ul class="weui_media_info">
						<li class="weui_media_info_meta">馆藏(1) / 可借(1) </li>
					</ul>
				</div>
			</div>
		</div>
	</div>
</div>`

func TestParseSearchResults(t *testing.T) {
	result, err := parseSearchResults(testSearchHTML, 1)
	require.NoError(t, err)
	require.Equal(t, 2291, result.Total)
	require.Equal(t, 1, result.Page)
	require.Equal(t, 10, result.PageSize)
	require.Len(t, result.Results, 3)

	// 第一条
	r0 := result.Results[0]
	require.Equal(t, "0001028093", r0.ID)
	require.Equal(t, "大河奔流:中国共产党人的精神故事", r0.Title)
	require.Equal(t, "D261/H51", r0.CallNo)
	require.Equal(t, "陈晋主编", r0.Author)
	require.Equal(t, "中国民主法制出版社", r0.Publisher)
	require.Equal(t, "2025", r0.PubYear)
	require.Equal(t, 2, r0.TotalCount)
	require.Equal(t, 2, r0.AvailCount)

	// 第二条
	r1 := result.Results[1]
	require.Equal(t, "0001028685", r1.ID)
	require.Equal(t, "简易哲学纲要", r1.Title)
	require.Equal(t, "B0/H112", r1.CallNo)
	require.Equal(t, "蔡元培著", r1.Author)

	// 第三条 - 多作者
	r2 := result.Results[2]
	require.Equal(t, "0001031966", r2.ID)
	require.Equal(t, "时代问答:从这里读懂中国", r2.Title)
	require.Equal(t, "D610/H80", r2.CallNo)
	require.Equal(t, "主编陈晋, 沈壮海", r2.Author)
}

func TestParseBookDetail(t *testing.T) {
	detail, err := parseBookDetail(testDetailHTML, "0001028093")
	require.NoError(t, err)
	require.Equal(t, "0001028093", detail.ID)
	require.Equal(t, "大河奔流:中国共产党人的精神故事", detail.Title)
	require.Equal(t, []string{"陈晋"}, detail.Authors)
	require.Equal(t, "中国民主法制出版社", detail.Publisher)
	require.Equal(t, "2025", detail.PubYear)
	require.Equal(t, "978-7-5162-3837-0", detail.ISBN)

	require.Len(t, detail.Holdings, 2)

	h0 := detail.Holdings[0]
	require.Equal(t, "D261/H51", h0.CallNo)
	require.Equal(t, "本部 — 本部社科图书第一借阅室", h0.Location)
	require.Equal(t, 1, h0.Total)
	require.Equal(t, 1, h0.Available)

	h1 := detail.Holdings[1]
	require.Equal(t, "D261/H51", h1.CallNo)
	require.Equal(t, "东区 — 东区社科图书第一借阅室", h1.Location)
	require.Equal(t, 1, h1.Total)
	require.Equal(t, 1, h1.Available)
}

func TestExtractCallNo(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"D261/H51陈晋主编", "D261/H51"},
		{"B0/H112蔡元培著", "B0/H112"},
		{"A752/H247陶鲁笳著", "A752/H247"},
		{"A84/H112主编石红梅", "A84/H112"},
		{"A841.691/H19宋贵伦著", "A841.691/H19"},
		{"D610/H80主编陈晋, 沈壮海", "D610/H80"},
		{"I207.411/H42", "I207.411/H42"},
		{"K270.7/H14", "K270.7/H14"},
		{"I207.411/H140/A", "I207.411/H140/A"},
		// 无索书号
		{"", ""},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := extractCallNo(tt.input)
			require.Equal(t, tt.want, got)
		})
	}
}
