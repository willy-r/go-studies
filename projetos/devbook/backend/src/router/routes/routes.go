package routes

import (
	"backend/src/middlewares"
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
	routes := usersRoutes
	routes = append(routes, loginRoute)
	routes = append(routes, postsRoutes...)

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

	return r
}
