package interfaces

import "github.com/domye/campus/internal/library/application"

// service 图书馆业务服务的消费方接口。
type service interface {
	GetBookDetail(id string) (*application.BookDetail, error)
	SearchBooks(keyword string, page int) (*application.SearchResponse, error)
}
