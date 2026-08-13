package service

import (
	"campusmart/search-service/core/global"
	"campusmart/search-service/core/searcher"
	"campusmart/search-service/core/searcher/model"
)

type Base struct {
	Container *searcher.Container
}

func NewBase() *Base {
	return &Base{
		Container: global.Container,
	}
}

func (b *Base) Query(request *model.SearchRequest) (*model.SearchResult, error) {
	return b.Container.GetDataBase(request.Database).MultiSearch(request)
}
