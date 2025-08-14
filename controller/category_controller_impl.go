package controller

import (
	"github.com/julienschmidt/httprouter"
	"net/http"
	"strconv"

	"golang-resufull-api/helper"
	"golang-resufull-api/model/web"
	"golang-resufull-api/service"
)

type CategoryControllerImpl struct {
	//INFO: karena category service berbentuk interface kita tidak perlu set sebagai pointer
	CategoryService service.CategoryService
}

// INFO: di pemograman OOP ini mirip dengan polymorphism
func NewCategoryController(categoryService service.CategoryService) *CategoryControllerImpl {
	return &CategoryControllerImpl{
		CategoryService: categoryService,
	}
}

func (controller *CategoryControllerImpl) Create(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	categoryCreateRequest := web.CategoryCreateRequest{}

	//INFO: karena request.Body balikannya io.Reader maka kita bisa langsung decode
	//decoder := json.NewDecoder(request.Body)
	//err := decoder.Decode(&categoryCreateRequest)
	//helper.PanicError(err)
	helper.ReadFromRequestBody(request, &categoryCreateRequest)

	categoryResponse := controller.CategoryService.Create(request.Context(), categoryCreateRequest)
	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: http.StatusText(http.StatusOK),
		Data:   categoryResponse,
	}

	//writer.Header().Set("Content-Type", "application/json")
	//encoder := json.NewEncoder(writer)
	//err = encoder.Encode(webResponse)
	//helper.PanicError(err)
	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *CategoryControllerImpl) Update(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	//INFO: karena request.Body balikannya io.Reader maka kita bisa langsung decode
	categoryUpdateRequest := web.CategoryUpdateRequest{}

	//decoder := json.NewDecoder(request.Body)
	//err := decoder.Decode(&categoryUpdateRequest)
	//helper.PanicError(err)
	helper.ReadFromRequestBody(request, &categoryUpdateRequest)

	categoryId := params.ByName("categoryId")
	id, err := strconv.Atoi(categoryId)
	helper.PanicError(err)

	categoryUpdateRequest.Id = id

	categoryResponse := controller.CategoryService.Update(request.Context(), categoryUpdateRequest)
	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: http.StatusText(http.StatusOK),
		Data:   categoryResponse,
	}

	//writer.Header().Set("Content-Type", "application/json")
	//encoder := json.NewEncoder(writer)
	//err = encoder.Encode(webResponse)
	//helper.PanicError(err)
	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *CategoryControllerImpl) Delete(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	categoryId := params.ByName("categoryId")
	id, err := strconv.Atoi(categoryId)
	helper.PanicError(err)

	controller.CategoryService.Delete(request.Context(), id)
	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: http.StatusText(http.StatusOK),
	}

	//writer.Header().Set("Content-Type", "application/json")
	//encoder := json.NewEncoder(writer)
	//err = encoder.Encode(webResponse)
	//helper.PanicError(err)
	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *CategoryControllerImpl) FindById(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	categoryId := params.ByName("categoryId")
	id, err := strconv.Atoi(categoryId)
	helper.PanicError(err)

	categoryResponse := controller.CategoryService.FindById(request.Context(), id)
	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: http.StatusText(http.StatusOK),
		Data:   categoryResponse,
	}

	//writer.Header().Set("Content-Type", "application/json")
	//encoder := json.NewEncoder(writer)
	//err = encoder.Encode(webResponse)
	//helper.PanicError(err)
	helper.WriteToResponseBody(writer, webResponse)
}

func (controller *CategoryControllerImpl) FindAll(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
	categoryResponses := controller.CategoryService.FindAll(request.Context())
	webResponse := web.WebResponse{
		Code:   http.StatusOK,
		Status: http.StatusText(http.StatusOK),
		Data:   categoryResponses,
	}

	//writer.Header().Set("Content-Type", "application/json")
	//encoder := json.NewEncoder(writer)
	//err := encoder.Encode(webResponse)
	//helper.PanicError(err)
	helper.WriteToResponseBody(writer, webResponse)
}
