package routes

import (
	"backend/src/controllers"
	"net/http"
)

var usersRoutes = []Route{
	{
		Uri:      "/users",
		Method:   http.MethodPost,
		Func:     controllers.CreateUser,
		NeedAuth: false,
	},
	{
		Uri:      "/users",
		Method:   http.MethodGet,
		Func:     controllers.GetUsers,
		NeedAuth: true,
	},
	{
		Uri:      "/users/{id}",
		Method:   http.MethodGet,
		Func:     controllers.GetUser,
		NeedAuth: true,
	},
	{
		Uri:      "/users/{id}",
		Method:   http.MethodPut,
		Func:     controllers.UpdateUser,
		NeedAuth: true,
	},
	{
		Uri:      "/users/{id}",
		Method:   http.MethodDelete,
		Func:     controllers.DeleteUser,
		NeedAuth: true,
	},
	{
		Uri:      "/users/{user_id}/follow",
		Method:   http.MethodPost,
		Func:     controllers.FollowUser,
		NeedAuth: true,
	},
	{
		Uri:      "/users/{user_id}/unfollow",
		Method:   http.MethodPost,
		Func:     controllers.UnfollowUser,
		NeedAuth: true,
	},
	{
		Uri:      "/users/{user_id}/followers",
		Method:   http.MethodGet,
		Func:     controllers.GetFollowers,
		NeedAuth: true,
	},
	{
		Uri:      "/users/{user_id}/following",
		Method:   http.MethodGet,
		Func:     controllers.GetFollowing,
		NeedAuth: true,
	},
	{
		Uri:      "/users/{id}/update-password",
		Method:   http.MethodPost,
		Func:     controllers.UpdatePassword,
		NeedAuth: true,
	},
}
