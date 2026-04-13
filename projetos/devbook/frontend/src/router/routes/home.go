package routes

import (
	"frontend/src/controllers"
	"net/http"
)

var homeRoute = Route{
	Uri:      "/home",
	Method:   http.MethodGet,
	Func:     controllers.LoadHomePage,
	NeedAuth: true,
}
