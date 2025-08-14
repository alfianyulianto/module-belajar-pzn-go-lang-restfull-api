package main

import (
	_ "github.com/go-sql-driver/mysql"
	"net/http"

	"golang-resufull-api/helper"
	"golang-resufull-api/middleware"
)

func NewServer(authMiddleware *middleware.AuthMiddleware) *http.Server {
	return &http.Server{
		Addr:    "localhost:3000",
		Handler: authMiddleware,
	}
}

func main() {
	//db := app.NewDB()
	//validate := validator.New()
	//categoryRepository := repository.NewCategoryRepository()
	//categoryService := service.NewCategoryService(categoryRepository, db, validate)
	//categoryController := controller.NewCategoryController(categoryService)
	//
	//router := app.NewRouter(categoryController)
	//server := http.Server{
	//	//INFO: seusiakan dengan api spec
	//	Addr:    "localhost:3000",
	//	Handler: middleware.NewAuthMiddleware(router),
	//}

	server := InitializedServe()
	err := server.ListenAndServe()
	helper.PanicError(err)
}
