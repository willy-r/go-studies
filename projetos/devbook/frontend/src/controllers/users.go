package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"frontend/src/cookies"
	"frontend/src/models"
	"frontend/src/requests"
	"frontend/src/responses"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func RegisterUser(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	user, err := json.Marshal(models.User{
		Name:     r.FormValue("name"),
		Email:    r.FormValue("email"),
		Nick:     r.FormValue("nick"),
		Password: r.FormValue("password"),
	})
	if err != nil {
		responses.JsonResponse(w, http.StatusBadRequest, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	res, err := requests.Request(http.MethodPost, "/users", bytes.NewBuffer(user))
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

	responses.JsonResponse(w, res.StatusCode, nil)
}

func UnfollowUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	userId, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		responses.JsonResponse(w, http.StatusBadRequest, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	res, err := requests.RequestWithAuth(r, http.MethodPost, fmt.Sprintf("/users/%d/unfollow", userId), nil)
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

	responses.JsonResponse(w, res.StatusCode, nil)
}

func FollowUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	userId, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		responses.JsonResponse(w, http.StatusBadRequest, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	res, err := requests.RequestWithAuth(r, http.MethodPost, fmt.Sprintf("/users/%d/follow", userId), nil)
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

	responses.JsonResponse(w, res.StatusCode, nil)
}

func EditUser(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	user, err := json.Marshal(models.User{
		Name:  r.FormValue("name"),
		Email: r.FormValue("email"),
		Nick:  r.FormValue("nick"),
	})
	if err != nil {
		responses.JsonResponse(w, http.StatusBadRequest, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	cookie, _ := cookies.Read(r)
	userId, _ := strconv.ParseUint(cookie.UserId, 10, 64)

	res, err := requests.RequestWithAuth(r, http.MethodPut, fmt.Sprintf("/users/%d", userId), bytes.NewBuffer(user))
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

	responses.JsonResponse(w, res.StatusCode, nil)
}

func UpdatePassword(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	passwords, err := json.Marshal(models.Password{
		NewPassword:     r.FormValue("new_password"),
		CurrentPassword: r.FormValue("current_password"),
	})
	if err != nil {
		responses.JsonResponse(w, http.StatusBadRequest, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	cookie, _ := cookies.Read(r)
	userId, _ := strconv.ParseUint(cookie.UserId, 10, 64)

	res, err := requests.RequestWithAuth(r, http.MethodPost, fmt.Sprintf("/users/%d/update-password", userId), bytes.NewBuffer(passwords))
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

	responses.JsonResponse(w, res.StatusCode, nil)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	cookie, _ := cookies.Read(r)
	userId, _ := strconv.ParseUint(cookie.UserId, 10, 64)

	res, err := requests.RequestWithAuth(r, http.MethodDelete, fmt.Sprintf("/users/%d", userId), nil)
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

	responses.JsonResponse(w, res.StatusCode, nil)
}
