package domain

import (
	"crypto/md5"
	"encoding/hex"
)

// ConvertNewsItems 将 domain NewsItem 转换为 domain NewsItem（语义转换，实际是同一类型）。
func ConvertNewsItems(items []NewsItem) []NewsItem {
	if items == nil {
		return nil
	}
	result := make([]NewsItem, len(items))
	copy(result, items)
	return result
}

// ToOldNewsItems 将 domain NewsItem 转换为 domain NewsItem（语义转换，实际是同一类型）。
func ToOldNewsItems(items []NewsItem) []NewsItem {
	if items == nil {
		return nil
	}
	result := make([]NewsItem, len(items))
	copy(result, items)
	return result
}

// ConvertArticleContent 将 domain ArticleContent 转换为 domain ArticleContent。
func ConvertArticleContent(c *ArticleContent) *ArticleContent {
	if c == nil {
		return nil
	}
	return &ArticleContent{Title: c.Title, Content: c.Content}
}

// ToOldArticleContent 将 domain ArticleContent 转换为 domain ArticleContent。
func ToOldArticleContent(c *ArticleContent) *ArticleContent {
	if c == nil {
		return nil
	}
	return &ArticleContent{Title: c.Title, Content: c.Content}
}

// MD5Hash 计算字符串的 MD5 哈希值。
func MD5Hash(s string) string {
	h := md5.Sum([]byte(s))
	return hex.EncodeToString(h[:])
}
