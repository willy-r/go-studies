package routes

import (
	"frontend/src/controllers"
	"net/http"
)

var loginRoutes = []Route{
	{
		Uri:      "/",
		Method:   http.MethodGet,
		Func:     controllers.LoadLoginPage,
		NeedAuth: false,
	},
	{
		Uri:      "/login",
		Method:   http.MethodGet,
		Func:     controllers.LoadLoginPage,
		NeedAuth: false,
	},
	{
		Uri:      "/login",
		Method:   http.MethodPost,
		Func:     controllers.LoginUser,
		NeedAuth: false,
	},
}
