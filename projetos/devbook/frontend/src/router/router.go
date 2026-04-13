package router

import (
	"frontend/src/router/routes"
	"net/http"

	"github.com/gorilla/mux"
)

func Generate() http.Handler {
	r := mux.NewRouter()
	return routes.Configure(r)
}
