package test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/go-playground/validator/v10"
	_ "github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang-resufull-api/app"
	"golang-resufull-api/controller"
	"golang-resufull-api/helper"
	"golang-resufull-api/middleware"
	"golang-resufull-api/model/domain"
	"golang-resufull-api/repository"
	"golang-resufull-api/service"
)

func setupTestDB() *sql.DB {
	db, err := sql.Open("mysql", "root@tcp(localhost:3306)/belajar_golang_restfull_api_test")
	helper.PanicError(err)

	db.SetMaxIdleConns(5)
	db.SetMaxOpenConns(20)
	db.SetConnMaxIdleTime(10 * time.Minute)
	db.SetConnMaxLifetime(60 * time.Minute)
	return db
}

func setupRouter(db *sql.DB) http.Handler {
	validate := validator.New()
	categoryRepository := repository.NewCategoryRepository()
	categoryService := service.NewCategoryService(categoryRepository, db, validate)
	categoryController := controller.NewCategoryController(categoryService)

	router := app.NewRouter(categoryController)

	return middleware.NewAuthMiddleware(router)
}

func truncateCategory(db *sql.DB) {
	db.Exec("TRUNCATE category")
}

func TestCreateCategorySuccess(t *testing.T) {
	db := setupTestDB()
	truncateCategory(db)
	router := setupRouter(db)

	requestBody := strings.NewReader(`{"name":"Gadget"}`)
	request := httptest.NewRequest(http.MethodPost, "http://localhost/api/categories", requestBody)
	request.Header.Add("Content-Type", "application/json")
	request.Header.Add("Accept", "application/json")
	request.Header.Add("X-API-KEY", "password")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 200, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)
	fmt.Println(responseBody)

	//INFO: karena responseBody["code"] datanya berupa interface kosong kita konversi ke float64, kemudian baru konevrsi ke int
	assert.Equal(t, 200, int(responseBody["code"].(float64)))

	assert.Equal(t, "OK", responseBody["status"])

	//INFO: karena responseBody["data"] datanya berupa interface kosong kita konversi ke map, kemudian baru mengambil namenya
	assert.Equal(t, "Gadget", responseBody["data"].(map[string]interface{})["name"])
}

func TestCreateCategoryFailed(t *testing.T) {
	db := setupTestDB()
	truncateCategory(db)
	router := setupRouter(db)

	//INFO: kita tidak mengirim name
	requestBody := strings.NewReader(`{"name" :""}`)
	request := httptest.NewRequest(http.MethodPost, "http://localhost/api/categories", requestBody)
	request.Header.Add("Content-Type", "application/json")
	request.Header.Add("X-API-KEY", "password")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 400, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	fmt.Println(responseBody)
	json.Unmarshal(body, &responseBody)

	//INFO: karena responseBody["code"] datanya berupa interface kosong kita konversi ke float64, kemudian baru konevrsi ke int
	assert.Equal(t, 400, int(responseBody["code"].(float64)))

	assert.Equal(t, "BAD_REQUEST", responseBody["status"])
}

func TestUpdateCategorySuccess(t *testing.T) {
	db := setupTestDB()
	truncateCategory(db)
	router := setupRouter(db)

	//INFO: kita perlu create data dulu baru update
	tx, err := db.Begin()
	helper.PanicError(err)
	categoryRepository := repository.NewCategoryRepository()
	category := categoryRepository.Save(context.Background(), tx, domain.Category{
		Name: "Gadget",
	})
	helper.CommitOrRollback(tx)

	fmt.Println(category)

	requestBody := strings.NewReader(`{"name":"Gadget"}`)
	//INFO: karena category.Id merupakan integer kita tidak bisa langsung concate dengan string maka kita konversi
	request := httptest.NewRequest(http.MethodPut, "http://localhost/api/categories/"+strconv.Itoa(category.Id), requestBody)
	request.Header.Add("Content-Type", "application/json")
	request.Header.Add("Accept", "application/json")
	request.Header.Add("X-API-KEY", "password")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 200, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)
	fmt.Println(responseBody) // map[code:200 data:map[id:1 name:Gadget] status:OK]

	//INFO: karena responseBody["code"] datanya berupa interface kosong kita konversi ke float64, kemudian baru konevrsi ke int
	assert.Equal(t, 200, int(responseBody["code"].(float64)))

	assert.Equal(t, "OK", responseBody["status"])

	//INFO: karena responseBody["data"] datanya berupa interface kosong kita konversi ke map, kemudian baru mengambil namenya
	assert.Equal(t, category.Id, int(responseBody["data"].(map[string]interface{})["id"].(float64)))
	assert.Equal(t, "Gadget", responseBody["data"].(map[string]interface{})["name"])
}

func TestUpdateCategoryFailed(t *testing.T) {
	db := setupTestDB()
	truncateCategory(db)
	router := setupRouter(db)

	//INFO: kita perlu create data dulu baru update
	tx, err := db.Begin()
	helper.PanicError(err)
	categoryRepository := repository.NewCategoryRepository()
	category := categoryRepository.Save(context.Background(), tx, domain.Category{
		Name: "Gadget",
	})
	helper.CommitOrRollback(tx)

	fmt.Println(category)

	//INFO: kita tidak mengirim name
	requestBody := strings.NewReader(`{"name":""}`)
	//INFO: karena category.Id merupakan integer kita tidak bisa langsung concate dengan string maka kita konversi
	request := httptest.NewRequest(http.MethodPut, "http://localhost/api/categories/"+strconv.Itoa(category.Id), requestBody)
	request.Header.Add("Content-Type", "application/json")
	request.Header.Add("Accept", "application/json")
	request.Header.Add("X-API-KEY", "password")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 400, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)
	fmt.Println(responseBody) // map[code:200 data:map[id:1 name:Gadget] status:OK]

	//INFO: karena responseBody["code"] datanya berupa interface kosong kita konversi ke float64, kemudian baru konevrsi ke int
	assert.Equal(t, 400, int(responseBody["code"].(float64)))

	assert.Equal(t, "BAD_REQUEST", responseBody["status"])
}

func TestGetCategorySuccess(t *testing.T) {
	db := setupTestDB()
	truncateCategory(db)
	router := setupRouter(db)

	//INFO: kita perlu create data dulu baru get by id
	tx, err := db.Begin()
	helper.PanicError(err)
	categoryRepository := repository.NewCategoryRepository()
	category := categoryRepository.Save(context.Background(), tx, domain.Category{
		Name: "Gadget",
	})
	helper.CommitOrRollback(tx)

	fmt.Println(category)

	//INFO: karena category.Id merupakan integer kita tidak bisa langsung concate dengan string maka kita konversi
	request := httptest.NewRequest(http.MethodGet, "http://localhost/api/categories/"+strconv.Itoa(category.Id), nil)
	request.Header.Add("Accept", "application/json")
	request.Header.Add("X-API-KEY", "password")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 200, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)
	fmt.Println(responseBody) // map[code:200 data:map[id:1 name:Gadget] status:OK]

	//INFO: karena responseBody["code"] datanya berupa interface kosong kita konversi ke float64, kemudian baru konevrsi ke int
	assert.Equal(t, 200, int(responseBody["code"].(float64)))

	assert.Equal(t, "OK", responseBody["status"])

	//INFO: karena responseBody["data"] datanya berupa interface kosong kita konversi ke map, kemudian baru mengambil namenya
	assert.Equal(t, category.Id, int(responseBody["data"].(map[string]interface{})["id"].(float64)))
	assert.Equal(t, category.Name, responseBody["data"].(map[string]interface{})["name"])
}

func TestGetCategoryFailed(t *testing.T) {
	db := setupTestDB()
	truncateCategory(db)
	router := setupRouter(db)

	request := httptest.NewRequest(http.MethodGet, "http://localhost/api/categories/404", nil)
	request.Header.Add("Accept", "application/json")
	request.Header.Add("X-API-KEY", "password")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 404, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)
	fmt.Println(responseBody)

	//INFO: karena responseBody["code"] datanya berupa interface kosong kita konversi ke float64, kemudian baru konevrsi ke int
	assert.Equal(t, 404, int(responseBody["code"].(float64)))

	assert.Equal(t, "NOT_FOUND", responseBody["status"])
}

func TestDeleteCategoruSuccess(t *testing.T) {
	db := setupTestDB()
	truncateCategory(db)
	router := setupRouter(db)

	//INFO: kita perlu create data dulu baru delete
	tx, err := db.Begin()
	helper.PanicError(err)
	categoryRepository := repository.NewCategoryRepository()
	category := categoryRepository.Save(context.Background(), tx, domain.Category{
		Name: "Gadget",
	})
	helper.CommitOrRollback(tx)

	fmt.Println(category)

	//INFO: karena category.Id merupakan integer kita tidak bisa langsung concate dengan string maka kita konversi
	request := httptest.NewRequest(http.MethodDelete, "http://localhost/api/categories/"+strconv.Itoa(category.Id), nil)
	request.Header.Add("Accept", "application/json")
	request.Header.Add("X-API-KEY", "password")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 200, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)
	fmt.Println(responseBody) // map[code:200 data:map[id:1 name:Gadget] status:OK]

	//INFO: karena responseBody["code"] datanya berupa interface kosong kita konversi ke float64, kemudian baru konevrsi ke int
	assert.Equal(t, 200, int(responseBody["code"].(float64)))

	assert.Equal(t, "OK", responseBody["status"])
}

func TestDeleteCategoryFailed(t *testing.T) {
	db := setupTestDB()
	truncateCategory(db)
	router := setupRouter(db)

	request := httptest.NewRequest(http.MethodDelete, "http://localhost/api/categories/404", nil)
	request.Header.Add("Accept", "application/json")
	request.Header.Add("X-API-KEY", "password")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 404, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)
	fmt.Println(responseBody)

	//INFO: karena responseBody["code"] datanya berupa interface kosong kita konversi ke float64, kemudian baru konevrsi ke int
	assert.Equal(t, 404, int(responseBody["code"].(float64)))

	assert.Equal(t, "NOT_FOUND", responseBody["status"])
}

func TestListCategorySuccess(t *testing.T) {
	db := setupTestDB()
	truncateCategory(db)
	router := setupRouter(db)

	//INFO: kita perlu create data dulu baru get all
	tx, err := db.Begin()
	helper.PanicError(err)
	categoryRepository := repository.NewCategoryRepository()
	category1 := categoryRepository.Save(context.Background(), tx, domain.Category{
		Name: "Gadget",
	})
	category2 := categoryRepository.Save(context.Background(), tx, domain.Category{
		Name: "Laptop",
	})
	helper.CommitOrRollback(tx)

	fmt.Println(category1)
	fmt.Println(category2)

	request := httptest.NewRequest(http.MethodGet, "http://localhost/api/categories", nil)
	request.Header.Add("Accept", "application/json")
	request.Header.Add("X-API-KEY", "password")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 200, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)
	fmt.Println(responseBody) // map[code:200 data:[map[id:1 name:Gadget] map[id:2 name:Laptop]] status:OK]

	//INFO: karena responseBody["code"] datanya berupa interface kosong kita konversi ke float64, kemudian baru konevrsi ke int
	assert.Equal(t, 200, int(responseBody["code"].(float64)))

	assert.Equal(t, "OK", responseBody["status"])

	//INFO: kita konversi
	var categories = responseBody["data"].([]interface{})

	categoryResponse1 := categories[0].(map[string]interface{})
	categoryResponse2 := categories[1].(map[string]interface{})

	assert.Equal(t, category1.Id, int(categoryResponse1["id"].(float64)))
	assert.Equal(t, category1.Name, categoryResponse1["name"])

	assert.Equal(t, category2.Id, int(categoryResponse2["id"].(float64)))
	assert.Equal(t, category2.Name, categoryResponse2["name"])
}

func TestUnathorized(t *testing.T) {
	db := setupTestDB()
	truncateCategory(db)
	router := setupRouter(db)

	request := httptest.NewRequest(http.MethodGet, "http://localhost/api/categories", nil)
	request.Header.Add("Accept", "application/json")
	//INFO: pakai api key yang salah
	request.Header.Add("X-API-KEY", "salah")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 401, response.StatusCode)

	body, _ := io.ReadAll(response.Body)
	var responseBody map[string]interface{}
	json.Unmarshal(body, &responseBody)
	fmt.Println(responseBody) // map[code:200 data:[map[id:1 name:Gadget] map[id:2 name:Laptop]] status:OK]

	assert.Equal(t, 401, int(responseBody["code"].(float64)))
	assert.Equal(t, "UNAUTHORIZED", responseBody["status"])
}
