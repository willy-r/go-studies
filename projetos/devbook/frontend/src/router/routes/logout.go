package routes

import (
	"frontend/src/controllers"
	"net/http"
)

var logoutRoute = Route{
	Uri:      "/logout",
	Method:   http.MethodGet,
	Func:     controllers.LogoutUser,
	NeedAuth: false,
}
