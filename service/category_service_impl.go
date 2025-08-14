package service

import (
	"context"
	"database/sql"
	"github.com/go-playground/validator/v10"

	"golang-resufull-api/exception"
	"golang-resufull-api/helper"
	"golang-resufull-api/model/domain"
	"golang-resufull-api/model/web"
	"golang-resufull-api/repository"
)

type CategoryServiceImpl struct {
	// INFO: kita butuh repository karena digunakan untuk manipulasi data
	CategoryRepository repository.CategoryRepository

	// INFO: kita butuh koneksi ke databasenya
	// INFO: karena DB merupakan stuct maka kita butuh tambahkan pointer
	DB *sql.DB

	// INFO: untuk melakukan validation
	Validate *validator.Validate
}

func NewCategoryService(categoryRepository repository.CategoryRepository, DB *sql.DB, validate *validator.Validate) CategoryService {
	return &CategoryServiceImpl{
		CategoryRepository: categoryRepository,
		DB:                 DB,
		Validate:           validate,
	}
}

func (service *CategoryServiceImpl) Create(ctx context.Context, request web.CategoryCreateRequest) web.CategoryResponse {
	// INFO: untuk melakukan validation
	err := service.Validate.Struct(request)
	helper.PanicError(err)

	tx, err := service.DB.Begin()
	helper.PanicError(err)

	// INFO karena kita menggunakan database transactional maka ketika ada error kita harus rollback
	//defer func() {
	//	err := recover()
	//	if err != nil {
	//		errorRollback := tx.Rollback()
	//		helper.PanicError(errorRollback)
	//		panic(err)
	//	} else {
	//		errorCommit := tx.Commit()
	//		helper.PanicError(errorCommit)
	//	}
	//}()
	defer helper.CommitOrRollback(tx)

	category := domain.Category{
		Name: request.Name,
	}

	category = service.CategoryRepository.Save(ctx, tx, category)

	return helper.ToCategoryReponse(category)
}

func (service *CategoryServiceImpl) Update(ctx context.Context, request web.CategoryUpdateRequest) web.CategoryResponse {
	// INFO: untuk melakukan validation
	err := service.Validate.Struct(request)
	helper.PanicError(err)

	tx, err := service.DB.Begin()
	helper.PanicError(err)

	// INFO karena kita menggunakan database transactional maka ketika ada error kita harus rollback
	defer helper.CommitOrRollback(tx)

	// INFO: validasi dulu untuk cek apakah category by id ada
	category, err := service.CategoryRepository.FindById(ctx, tx, request.Id)
	//helper.PanicError(err)
	if err != nil {
		//INFO: digunakan untuk not found error
		panic(exception.NewNotFoundError(err.Error()))
		//panic(&exception.NotFoundError{Message: err.Error()}) // bisa seperti ini
	}

	category.Name = request.Name

	category = service.CategoryRepository.Update(ctx, tx, category)

	return helper.ToCategoryReponse(category)
}

func (service *CategoryServiceImpl) Delete(ctx context.Context, categoryId int) {
	tx, err := service.DB.Begin()
	helper.PanicError(err)

	// INFO karena kita menggunakan database transactional maka ketika ada error kita harus rollback
	defer helper.CommitOrRollback(tx)

	// INFO: validasi dulu untuk cek apakah category by id ada
	category, err := service.CategoryRepository.FindById(ctx, tx, categoryId)
	//helper.PanicError(err)
	if err != nil {
		//INFO: digunakan untuk not found error
		panic(exception.NewNotFoundError(err.Error()))
		//panic(&exception.NotFoundError{Message: err.Error()}) // bisa seperti ini
	}

	service.CategoryRepository.Delete(ctx, tx, category)
}

func (service *CategoryServiceImpl) FindById(ctx context.Context, categoryId int) web.CategoryResponse {
	tx, err := service.DB.Begin()
	helper.PanicError(err)

	// INFO karena kita menggunakan database transactional maka ketika ada error kita harus rollback
	defer helper.CommitOrRollback(tx)

	categry, err := service.CategoryRepository.FindById(ctx, tx, categoryId)
	//helper.PanicError(err)
	if err != nil {
		panic(exception.NewNotFoundError(err.Error()))
		//panic(&exception.NotFoundError{Message: err.Error()}) // bisa seperti ini
	}

	return helper.ToCategoryReponse(categry)
}

func (service *CategoryServiceImpl) FindAll(ctx context.Context) []web.CategoryResponse {
	tx, err := service.DB.Begin()
	helper.PanicError(err)

	// INFO karena kita menggunakan database transactional maka ketika ada error kita harus rollback
	defer helper.CommitOrRollback(tx)

	categories := service.CategoryRepository.FindAll(ctx, tx)

	var categoryReponses []web.CategoryResponse
	for _, category := range categories {
		categoryReponses = append(categoryReponses, helper.ToCategoryReponse(category))
	}
	return categoryReponses
}
