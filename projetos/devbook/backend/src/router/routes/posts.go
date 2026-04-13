package routes

import (
	"backend/src/controllers"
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
		Uri:      "/posts",
		Method:   http.MethodGet,
		Func:     controllers.GetPosts,
		NeedAuth: true,
	},
	{
		Uri:      "/posts/{id}",
		Method:   http.MethodGet,
		Func:     controllers.GetPost,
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
	{
		Uri:      "/posts/user/{user_id}",
		Method:   http.MethodGet,
		Func:     controllers.GetUserPosts,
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
}
