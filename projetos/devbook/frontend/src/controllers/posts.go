package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"frontend/src/models"
	"frontend/src/requests"
	"frontend/src/responses"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func CreatePost(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	post, err := json.Marshal(models.CreatePost{
		Title:   r.FormValue("title"),
		Content: r.FormValue("content"),
	})
	if err != nil {
		responses.JsonResponse(w, http.StatusBadRequest, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	res, err := requests.RequestWithAuth(r, http.MethodPost, "/posts", bytes.NewBuffer(post))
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

func LikePost(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	postId, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		responses.JsonResponse(w, http.StatusBadRequest, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	res, err := requests.RequestWithAuth(r, http.MethodPost, fmt.Sprintf("/posts/%d/like", postId), nil)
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

func DislikePost(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	postId, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		responses.JsonResponse(w, http.StatusBadRequest, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	res, err := requests.RequestWithAuth(r, http.MethodPost, fmt.Sprintf("/posts/%d/dislike", postId), nil)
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

func UpdatePost(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	postId, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		responses.JsonResponse(w, http.StatusBadRequest, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	r.ParseForm()

	post, err := json.Marshal(models.UpdatePost{
		Title:   r.FormValue("title"),
		Content: r.FormValue("content"),
	})
	if err != nil {
		responses.JsonResponse(w, http.StatusBadRequest, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	res, err := requests.RequestWithAuth(r, http.MethodPut, fmt.Sprintf("/posts/%d", postId), bytes.NewBuffer(post))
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

func DeletePost(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	postId, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		responses.JsonResponse(w, http.StatusBadRequest, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	res, err := requests.RequestWithAuth(r, http.MethodDelete, fmt.Sprintf("/posts/%d", postId), nil)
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
