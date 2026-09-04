package parser

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseSearchResultsRejectsUnexpectedPage(t *testing.T) {
	_, err := ParseSearchResults(`<html><body><div class="error">系统繁忙</div></body></html>`, 1)
	require.ErrorContains(t, err, "未找到图书检索结果结构")
}

func TestParseBookDetailRejectsUnexpectedPage(t *testing.T) {
	_, err := ParseBookDetail(`<html><body><div class="error">系统繁忙</div></body></html>`, "book-1")
	require.ErrorContains(t, err, "未找到图书详情")
}
