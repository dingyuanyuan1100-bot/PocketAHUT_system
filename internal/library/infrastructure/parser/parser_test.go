package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestParseSearchResults 解析检索结果：总数、索书号/作者/出版社/年份拆分、馆藏可借数。
func TestParseSearchResults(t *testing.T) {
	html := `<div class="weui_panel_hd">共128条结果</div>
<div class="weui_media_box weui_media_appmsg" href="/opac/item?id=abc123">
  <div class="weui_media_title">高等数学</div>
  <div class="weui_media_desc">T312 张三 / 高教社 / 2024</div>
  <div class="weui_media_info_meta">馆藏(5) / 可借(3)</div>
</div>`

	got, err := ParseSearchResults(html, 1)
	require.NoError(t, err)
	require.Equal(t, 128, got.Total)
	require.Equal(t, 1, got.Page)
	require.Equal(t, 10, got.PageSize)
	require.Len(t, got.Results, 1)

	it := got.Results[0]
	require.Equal(t, "abc123", it.ID)
	require.Equal(t, "高等数学", it.Title)
	require.Equal(t, "T312", it.CallNo)
	require.Equal(t, "张三", it.Author)
	require.Equal(t, "高教社", it.Publisher)
	require.Equal(t, "2024", it.PubYear)
	require.Equal(t, 5, it.TotalCount)
	require.Equal(t, 3, it.AvailCount)
}

// TestParseSearchResults_NoResults 无结果时 Results 为空切片而非 nil。
func TestParseSearchResults_NoResults(t *testing.T) {
	html := `<div class="weui_panel_hd">共0条结果</div>`

	got, err := ParseSearchResults(html, 1)
	require.NoError(t, err)
	require.Equal(t, 0, got.Total)
	require.NotNil(t, got.Results)
	require.Empty(t, got.Results)
}

// TestParseSearchResults_DescNoCallNo 描述无索书号时 Author 直接取作者段。
func TestParseSearchResults_DescNoCallNo(t *testing.T) {
	html := `<div class="weui_media_box weui_media_appmsg">
  <div class="weui_media_title">大学物理</div>
  <div class="weui_media_desc">李四 / 科学出版社 / 2020</div>
</div>`

	got, err := ParseSearchResults(html, 1)
	require.NoError(t, err)
	require.Len(t, got.Results, 1)
	it := got.Results[0]
	require.Equal(t, "大学物理", it.Title)
	require.Equal(t, "", it.CallNo)
	require.Equal(t, "李四", it.Author)
	require.Equal(t, "科学出版社", it.Publisher)
	require.Equal(t, "2020", it.PubYear)
	require.Equal(t, 0, it.TotalCount)
}

// TestParseBookDetail 解析详情：作者列表、出版信息、ISBN、馆藏。
func TestParseBookDetail(t *testing.T) {
	html := `<div class="weui_media_title">数据结构</div>
<div class="weui_media_desc"><a>张三</a><a>李四</a></div>
<div class="weui_media_info_meta">出版信息：清华大学出版社 / 2021</div>
<div class="weui_media_info_meta">ISBN：978-7-302-12345</div>
<div class="weui_panel">
  <div class="weui_panel_hd">馆藏信息</div>
  <div class="weui_media_box weui_media_appmsg">
    <div class="weui_media_title">TP311/12</div>
    <div class="weui_media_desc">3层阅览室</div>
    <div class="weui_media_info_meta">馆藏(2) / 可借(1)</div>
  </div>
</div>`

	got, err := ParseBookDetail(html, "book-1")
	require.NoError(t, err)
	require.Equal(t, "book-1", got.ID)
	require.Equal(t, "数据结构", got.Title)
	require.Equal(t, []string{"张三", "李四"}, got.Authors)
	require.Equal(t, "清华大学出版社", got.Publisher)
	require.Equal(t, "2021", got.PubYear)
	require.Equal(t, "978-7-302-12345", got.ISBN)
	require.Len(t, got.Holdings, 1)
	require.Equal(t, "TP311/12", got.Holdings[0].CallNo)
	require.Equal(t, "3层阅览室", got.Holdings[0].Location)
	require.Equal(t, 2, got.Holdings[0].Total)
	require.Equal(t, 1, got.Holdings[0].Available)
}

// TestParseBookDetail_NoHoldings 无馆藏面板时 Holdings 为空切片，不报错。
func TestParseBookDetail_NoHoldings(t *testing.T) {
	html := `<div class="weui_media_title">无馆藏书</div>
<div class="weui_media_info_meta">出版信息：某社 / 2019</div>`

	got, err := ParseBookDetail(html, "b2")
	require.NoError(t, err)
	require.Equal(t, "无馆藏书", got.Title)
	require.Empty(t, got.Authors)
	require.NotNil(t, got.Holdings)
	require.Empty(t, got.Holdings)
}

// TestParseSearchResults_MultiLetterCallNo 回归：中图法常见多字母前缀索书号不应泄漏进作者字段。
func TestParseSearchResults_MultiLetterCallNo(t *testing.T) {
	html := `<div class="weui_media_box weui_media_appmsg">
  <div class="weui_media_title">计算机网络</div>
  <div class="weui_media_desc">TP393 王五 / 电子工业出版社 / 2023</div>
</div>`

	got, err := ParseSearchResults(html, 1)

	require.NoError(t, err)
	require.Len(t, got.Results, 1)
	require.Equal(t, "TP393", got.Results[0].CallNo)
	require.Equal(t, "王五", got.Results[0].Author)
}
