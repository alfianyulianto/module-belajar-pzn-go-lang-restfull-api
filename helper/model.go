package helper

import (
	"golang-resufull-api/model/domain"
	"golang-resufull-api/model/web"
)

func ToCategoryReponse(category domain.Category) web.CategoryResponse {
	return web.CategoryResponse{
		Id:   category.Id,
		Name: category.Name,
	}
}
