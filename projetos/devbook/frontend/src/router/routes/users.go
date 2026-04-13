package routes

import (
	"frontend/src/controllers"
	"net/http"
)

var usersRoutes = []Route{
	{
		Uri:      "/register",
		Method:   http.MethodGet,
		Func:     controllers.LoadRegisterPage,
		NeedAuth: false,
	},
	{
		Uri:      "/users",
		Method:   http.MethodPost,
		Func:     controllers.RegisterUser,
		NeedAuth: false,
	},
	{
		Uri:      "/search-users",
		Method:   http.MethodGet,
		Func:     controllers.LoadUsersPage,
		NeedAuth: true,
	},
	{
		Uri:      "/users/{id}",
		Method:   http.MethodGet,
		Func:     controllers.LoadUserProfilePage,
		NeedAuth: true,
	},
	{
		Uri:      "/users/{id}/unfollow",
		Method:   http.MethodPost,
		Func:     controllers.UnfollowUser,
		NeedAuth: true,
	},
	{
		Uri:      "/users/{id}/follow",
		Method:   http.MethodPost,
		Func:     controllers.FollowUser,
		NeedAuth: true,
	},
	{
		Uri:      "/profile",
		Method:   http.MethodGet,
		Func:     controllers.LoadLoggedUserProfilePage,
		NeedAuth: true,
	},
	{
		Uri:      "/edit-profile",
		Method:   http.MethodGet,
		Func:     controllers.LoadEditProfilePage,
		NeedAuth: true,
	},
	{
		Uri:      "/edit-profile",
		Method:   http.MethodPut,
		Func:     controllers.EditUser,
		NeedAuth: true,
	},
	{
		Uri:      "/update-password",
		Method:   http.MethodGet,
		Func:     controllers.LoadUpdatePasswordPage,
		NeedAuth: true,
	},
	{
		Uri:      "/update-password",
		Method:   http.MethodPost,
		Func:     controllers.UpdatePassword,
		NeedAuth: true,
	},
	{
		Uri:      "/delete-user",
		Method:   http.MethodDelete,
		Func:     controllers.DeleteUser,
		NeedAuth: true,
	},
}
