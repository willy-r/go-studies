package routes

import (
	"frontend/src/controllers"
	"net/http"
)

var postsRoutes = []Route{
	{
		Uri:      "/posts",
		Method:   http.MethodPost,
		Func:     controllers.CreatePost,
		NeedAuth: true,
	},
	{
		Uri:      "/posts/{id}/like",
		Method:   http.MethodPost,
		Func:     controllers.LikePost,
		NeedAuth: true,
	},
	{
		Uri:      "/posts/{id}/dislike",
		Method:   http.MethodPost,
		Func:     controllers.DislikePost,
		NeedAuth: true,
	},
	{
		Uri:      "/posts/{id}/edit",
		Method:   http.MethodGet,
		Func:     controllers.LoadEditPostPage,
		NeedAuth: true,
	},
	{
		Uri:      "/posts/{id}",
		Method:   http.MethodPut,
		Func:     controllers.UpdatePost,
		NeedAuth: true,
	},
	{
		Uri:      "/posts/{id}",
		Method:   http.MethodDelete,
		Func:     controllers.DeletePost,
		NeedAuth: true,
	},
}
