package routes

import (
	"frontend/src/middlewares"
	"net/http"

	"github.com/gorilla/mux"
)

type Route struct {
	Uri      string
	Method   string
	Func     func(http.ResponseWriter, *http.Request)
	NeedAuth bool
}

func Configure(r *mux.Router) *mux.Router {
	routes := loginRoutes
	routes = append(routes, usersRoutes...)
	routes = append(routes, homeRoute)
	routes = append(routes, postsRoutes...)
	routes = append(routes, logoutRoute)

	for _, route := range routes {
		if route.NeedAuth {
			r.HandleFunc(
				route.Uri,
				middlewares.Logger(middlewares.Authenticate(route.Func)),
			).Methods(route.Method)
		} else {
			r.HandleFunc(
				route.Uri,
				middlewares.Logger(route.Func),
			).Methods(route.Method)
		}
	}

	fileServer := http.FileServer(http.Dir("./assets/"))
	r.PathPrefix("/assets/").Handler(http.StripPrefix("/assets/", fileServer))

	return r
}
