package controllers

import (
	"encoding/json"
	"fmt"
	"frontend/src/cookies"
	"frontend/src/models"
	"frontend/src/requests"
	"frontend/src/responses"
	"frontend/src/utils"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
)

func LoadLoginPage(w http.ResponseWriter, r *http.Request) {
	cookie, _ := cookies.Read(r)
	if cookie.Token != "" {
		http.Redirect(w, r, "/home", http.StatusFound)
		return
	}
	utils.ExecuteTemplate(w, "login.html", nil)
}

func LoadRegisterPage(w http.ResponseWriter, r *http.Request) {
	utils.ExecuteTemplate(w, "register.html", nil)
}

func LoadHomePage(w http.ResponseWriter, r *http.Request) {
	res, err := requests.RequestWithAuth(r, http.MethodGet, "/posts", nil)
	if err != nil {
		responses.JsonResponse(w, http.StatusInternalServerError, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}
	defer res.Body.Close()

	if res.StatusCode >= 400 {
		responses.HandleStatusCodeError(w, res)
		return
	}

	var posts []models.Post
	if err = json.NewDecoder(res.Body).Decode(&posts); err != nil {
		responses.JsonResponse(w, http.StatusUnprocessableEntity, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	cookie, _ := cookies.Read(r)
	userId, _ := strconv.ParseUint(cookie.UserId, 10, 64)

	utils.ExecuteTemplate(w, "home.html", struct {
		Posts  []models.Post
		UserId uint64
	}{
		Posts:  posts,
		UserId: userId,
	})
}

func LoadEditPostPage(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	postId, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		responses.JsonResponse(w, http.StatusBadRequest, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	res, err := requests.RequestWithAuth(r, http.MethodGet, fmt.Sprintf("/posts/%d", postId), nil)
	if err != nil {
		responses.JsonResponse(w, http.StatusInternalServerError, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}
	defer res.Body.Close()

	if res.StatusCode >= 400 {
		responses.HandleStatusCodeError(w, res)
		return
	}

	var post models.Post
	if err = json.NewDecoder(res.Body).Decode(&post); err != nil {
		responses.JsonResponse(w, http.StatusUnprocessableEntity, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	utils.ExecuteTemplate(w, "edit_post.html", post)
}

func LoadUsersPage(w http.ResponseWriter, r *http.Request) {
	nameOrNick := strings.ToLower(r.URL.Query().Get("user"))

	res, err := requests.RequestWithAuth(r, http.MethodGet, fmt.Sprintf("/users?user=%s", nameOrNick), nil)
	if err != nil {
		responses.JsonResponse(w, http.StatusInternalServerError, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}
	defer res.Body.Close()

	if res.StatusCode >= 400 {
		responses.HandleStatusCodeError(w, res)
		return
	}

	var users []models.UserResponse
	if err = json.NewDecoder(res.Body).Decode(&users); err != nil {
		responses.JsonResponse(w, http.StatusUnprocessableEntity, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	utils.ExecuteTemplate(w, "users.html", users)
}

func LoadUserProfilePage(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	userId, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		responses.JsonResponse(w, http.StatusBadRequest, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	cookie, _ := cookies.Read(r)
	loggedUserId, _ := strconv.ParseUint(cookie.UserId, 10, 64)

	if userId == loggedUserId {
		http.Redirect(w, r, "/profile", http.StatusFound)
		return
	}

	user, err := models.GetAllUserData(userId, r)
	if err != nil {
		responses.JsonResponse(w, http.StatusInternalServerError, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	utils.ExecuteTemplate(w, "user.html", struct {
		User         models.UserResponse
		LoggedUserId uint64
	}{
		User:         user,
		LoggedUserId: loggedUserId,
	})
}

func LoadLoggedUserProfilePage(w http.ResponseWriter, r *http.Request) {
	cookie, _ := cookies.Read(r)
	userId, _ := strconv.ParseUint(cookie.UserId, 10, 64)

	user, err := models.GetAllUserData(userId, r)
	if err != nil {
		responses.JsonResponse(w, http.StatusInternalServerError, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	utils.ExecuteTemplate(w, "profile.html", user)
}

func LoadEditProfilePage(w http.ResponseWriter, r *http.Request) {
	cookie, _ := cookies.Read(r)
	userId, _ := strconv.ParseUint(cookie.UserId, 10, 64)

	chann := make(chan models.UserResponse)
	go models.GetUserData(chann, userId, r)
	user := <-chann

	if user.Id == 0 {
		responses.JsonResponse(w, http.StatusInternalServerError, responses.ErrorResponse{
			Error: "failed to load user data",
		})
		return
	}

	utils.ExecuteTemplate(w, "edit_profile.html", user)
}

func LoadUpdatePasswordPage(w http.ResponseWriter, r *http.Request) {
	utils.ExecuteTemplate(w, "update_password.html", nil)
}
