package types

import "github.com/domye/campus/internal/library/domain"

// LibrarySearchResult 单本书检索结果项
type LibrarySearchResult = domain.SearchResult

// LibrarySearchResponse 检索响应
type LibrarySearchResponse = domain.SearchResponse

// LibraryHolding 馆藏信息条目
type LibraryHolding = domain.Holding

// LibraryBookDetail 图书详情
type LibraryBookDetail = domain.BookDetail
