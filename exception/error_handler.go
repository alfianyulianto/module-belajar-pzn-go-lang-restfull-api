package exception

import (
	"github.com/go-playground/validator/v10"
	"net/http"

	"golang-resufull-api/helper"
	"golang-resufull-api/model/web"
)

func ErrorHandler(writer http.ResponseWriter, request *http.Request, err interface{}) {

	//INFO: ketika ada not found error jangan menjalankan perintah lain langungs keluar menggunakan return
	if notFoundError(writer, request, err) {
		//INFO: ketika ada erorr notfounderror maka internalservererror tidak perlu dijalankan
		return
	}

	if validatorErrors(writer, request, err) {
		return
	}

	internalServerError(writer, request, err)
}

func validatorErrors(writer http.ResponseWriter, request *http.Request, err interface{}) bool {
	exception, ok := err.(validator.ValidationErrors)
	if ok {
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusBadRequest) // error 400

		webResponse := web.WebResponse{
			Code:   http.StatusBadRequest,
			Status: "BAD_REQUEST",
			Data:   exception.Error(),
		}

		helper.WriteToResponseBody(writer, webResponse)
		return true
	} else {
		return false
	}
}

func notFoundError(writer http.ResponseWriter, request *http.Request, err interface{}) bool {
	//INFO: err.() digunakan untuk konversi dari error ke notfounderror
	exception, ok := err.(NotFoundError)
	if ok {
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusNotFound) // error 404

		webResponse := web.WebResponse{
			Code:   http.StatusNotFound,
			Status: "NOT_FOUND",
			Data:   exception.Error,
			//Data:   exception.Error(), // bisa seperti ini
		}

		helper.WriteToResponseBody(writer, webResponse)
		return true
	} else {
		return false
	}
}

func internalServerError(writer http.ResponseWriter, request *http.Request, err interface{}) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusInternalServerError) // error 500

	webResponse := web.WebResponse{
		Code:   http.StatusInternalServerError,
		Status: "INTERNAL_SERVER_ERROR",
		Data:   err,
	}

	helper.WriteToResponseBody(writer, webResponse)
}
