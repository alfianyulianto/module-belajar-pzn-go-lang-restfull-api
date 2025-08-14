package middleware

import (
	"net/http"

	"golang-resufull-api/helper"
	"golang-resufull-api/model/web"
)

type AuthMiddleware struct {
	//INFO: jadi auth middleware akan digunakan dipaling atas untuk henlder, jadi kita buat Handler di dalam struct untuk meneruskan ke handler berikutnya
	Hendler http.Handler
}

func NewAuthMiddleware(hendler http.Handler) *AuthMiddleware {
	return &AuthMiddleware{Hendler: hendler}
}

func (middleware *AuthMiddleware) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if "password" == request.Header.Get("X-API-KEY") {
		//INFO lanjutkan ke middleware selanjutnya
		middleware.Hendler.ServeHTTP(writer, request)
	} else {
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusUnauthorized) // error 401

		webResponse := web.WebResponse{
			Code:   http.StatusUnauthorized,
			Status: "UNAUTHORIZED",
		}

		helper.WriteToResponseBody(writer, webResponse)
	}
}
