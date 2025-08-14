package service

import (
	"context"

	"golang-resufull-api/model/web"
)

//INFO: biasanya service itu kontraknya mengikuti jumlah apinya, karena satu api hanya memanggil satu function di service

type CategoryService interface {
	// INFO: request tidak bisa menggunakan domain, karena domain ranahnya repository

	// INFO: response tidak bisa return domain, karena bisa saja kita tidak menampilkan semua data di domain. misal jika ada data password maka tidak mungkin ditampilkan diresponse

	Create(ctx context.Context, request web.CategoryCreateRequest) web.CategoryResponse
	Update(ctx context.Context, request web.CategoryUpdateRequest) web.CategoryResponse
	Delete(ctx context.Context, categoryId int) // INFO: ketika delete cuma butuh Id dan tidak ada response
	FindById(ctx context.Context, categoryId int) web.CategoryResponse
	FindAll(ctx context.Context) []web.CategoryResponse
}
