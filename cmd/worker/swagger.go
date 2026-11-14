package main

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

func mountSwagger(router *http.ServeMux, assigned role) {
	base := "/swagger/" + string(assigned) + "/"
	router.Handle("GET "+base, httpSwagger.Handler(
		httpSwagger.URL(base+"doc.json"),
		httpSwagger.InstanceName(string(assigned)),
	))
}
