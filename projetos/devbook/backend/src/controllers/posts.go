package controllers

import (
	"backend/src/auth"
	"backend/src/database"
	"backend/src/models"
	"backend/src/repositories"
	"backend/src/responses"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func CreatePost(w http.ResponseWriter, r *http.Request) {
	tokenUserId, err := auth.ExtractUserId(r)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusUnauthorized, err)
		return
	}

	bodyRequest, err := io.ReadAll(r.Body)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusUnprocessableEntity, err)
		return
	}

	var post models.Post
	if err = json.Unmarshal(bodyRequest, &post); err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}
	post.AuthorId = tokenUserId

	if err = post.Handle(); err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	db, err := database.Connect()
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repository := repositories.NewPostsRepository(db)
	post.Id, err = repository.Create(post)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusCreated, post)
}

func GetPosts(w http.ResponseWriter, r *http.Request) {
	tokenUserId, err := auth.ExtractUserId(r)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusUnauthorized, err)
		return
	}

	db, err := database.Connect()
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repository := repositories.NewPostsRepository(db)
	posts, err := repository.Search(tokenUserId)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusOK, posts)
}

func GetPost(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	postId, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	db, err := database.Connect()
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repository := repositories.NewPostsRepository(db)
	post, err := repository.SearchById(postId)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusOK, post)
}

func UpdatePost(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	postId, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	tokenUserId, err := auth.ExtractUserId(r)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusUnauthorized, err)
		return
	}

	db, err := database.Connect()
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repository := repositories.NewPostsRepository(db)
	postDb, err := repository.SearchById(postId)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	if postDb.AuthorId != tokenUserId {
		responses.JsonErrorResponse(w, http.StatusForbidden, errors.New("Resource forbidden"))
		return
	}

	bodyRequest, err := io.ReadAll(r.Body)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusUnprocessableEntity, err)
		return
	}

	var post models.Post
	if err = json.Unmarshal(bodyRequest, &post); err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	if err = post.Handle(); err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	if err = repository.Update(postId, post); err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusNoContent, nil)
}

func DeletePost(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	postId, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	tokenUserId, err := auth.ExtractUserId(r)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusUnauthorized, err)
		return
	}

	db, err := database.Connect()
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repository := repositories.NewPostsRepository(db)
	postDb, err := repository.SearchById(postId)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	if postDb.AuthorId != tokenUserId {
		responses.JsonErrorResponse(w, http.StatusForbidden, errors.New("Resource forbidden"))
		return
	}

	if err = repository.Delete(postId); err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusNoContent, nil)
}

func GetUserPosts(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	userId, err := strconv.ParseUint(params["user_id"], 10, 64)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	db, err := database.Connect()
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repository := repositories.NewPostsRepository(db)
	posts, err := repository.SearchByUserId(userId)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusOK, posts)
}

func LikePost(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	postId, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	db, err := database.Connect()
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repository := repositories.NewPostsRepository(db)
	if err = repository.Like(postId); err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusNoContent, nil)
}

func DislikePost(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	postId, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	db, err := database.Connect()
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repository := repositories.NewPostsRepository(db)
	if err = repository.Dislike(postId); err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusNoContent, nil)
}
