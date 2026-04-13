package controllers

import (
	"backend/src/auth"
	"backend/src/database"
	"backend/src/models"
	"backend/src/repositories"
	"backend/src/responses"
	"backend/src/security"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
)

func CreateUser(w http.ResponseWriter, r *http.Request) {
	bodyRequest, err := io.ReadAll(r.Body)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusUnprocessableEntity, err)
		return
	}

	var u models.User
	if err = json.Unmarshal(bodyRequest, &u); err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	if err = u.Handle(false); err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	db, err := database.Connect()
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repository := repositories.NewUsersRepository(db)
	u.Id, err = repository.Create(u)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusCreated, u)
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	nameOrNick := strings.ToLower(r.URL.Query().Get("user"))

	db, err := database.Connect()
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repository := repositories.NewUsersRepository(db)
	users, err := repository.Search(nameOrNick)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusOK, users)
}

func GetUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)

	userId, err := strconv.ParseUint(params["id"], 10, 64)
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

	repository := repositories.NewUsersRepository(db)
	u, err := repository.SearchById(userId)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusOK, u)
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	userId, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	tokenUserId, err := auth.ExtractUserId(r)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusUnauthorized, err)
		return
	}

	if userId != tokenUserId {
		responses.JsonErrorResponse(w, http.StatusForbidden, errors.New("Resource forbidden"))
		return
	}

	bodyRequest, err := io.ReadAll(r.Body)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusUnprocessableEntity, err)
		return
	}

	var u models.User
	if err = json.Unmarshal(bodyRequest, &u); err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	if err = u.Handle(true); err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	db, err := database.Connect()
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repository := repositories.NewUsersRepository(db)
	if err = repository.Update(userId, u); err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusNoContent, nil)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	userId, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	tokenUserId, err := auth.ExtractUserId(r)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusUnauthorized, err)
		return
	}

	if userId != tokenUserId {
		responses.JsonErrorResponse(w, http.StatusForbidden, errors.New("Resource forbidden"))
		return
	}

	db, err := database.Connect()
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repository := repositories.NewUsersRepository(db)
	if err = repository.Delete(userId); err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusNoContent, nil)
}

func FollowUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	userId, err := strconv.ParseUint(params["user_id"], 10, 64)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	followerId, err := auth.ExtractUserId(r)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusUnauthorized, err)
		return
	}

	if followerId == userId {
		responses.JsonErrorResponse(w, http.StatusForbidden, errors.New("Resource forbidden"))
		return
	}

	db, err := database.Connect()
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repository := repositories.NewUsersRepository(db)
	if err = repository.Follow(userId, followerId); err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusCreated, nil)
}

func UnfollowUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	userId, err := strconv.ParseUint(params["user_id"], 10, 64)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	followerId, err := auth.ExtractUserId(r)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusUnauthorized, err)
		return
	}

	if followerId == userId {
		responses.JsonErrorResponse(w, http.StatusForbidden, errors.New("Resource forbidden"))
		return
	}

	db, err := database.Connect()
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repository := repositories.NewUsersRepository(db)
	if err = repository.Unfollow(userId, followerId); err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusNoContent, nil)
}

func GetFollowers(w http.ResponseWriter, r *http.Request) {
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

	repository := repositories.NewUsersRepository(db)
	followers, err := repository.SearchFollowers(userId)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusOK, followers)
}

func GetFollowing(w http.ResponseWriter, r *http.Request) {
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

	repository := repositories.NewUsersRepository(db)
	followers, err := repository.SearchFollowing(userId)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusOK, followers)
}

func UpdatePassword(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	userId, err := strconv.ParseUint(params["id"], 10, 64)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	tokenUserId, err := auth.ExtractUserId(r)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusUnauthorized, err)
		return
	}

	if userId != tokenUserId {
		responses.JsonErrorResponse(w, http.StatusForbidden, errors.New("Resource forbidden"))
		return
	}

	bodyRequest, err := io.ReadAll(r.Body)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusUnprocessableEntity, err)
		return
	}

	var p models.Password
	if err = json.Unmarshal(bodyRequest, &p); err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	db, err := database.Connect()
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repository := repositories.NewUsersRepository(db)
	dbHashedPassword, err := repository.SearchUserHashedPassword(userId)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	if err = security.CheckPassword(dbHashedPassword, p.CurrentPassword); err != nil {
		responses.JsonErrorResponse(w, http.StatusUnauthorized, errors.New("Invalid password"))
		return
	}

	newHashedPassword, err := security.Hash(p.NewPassword)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusBadRequest, err)
		return
	}

	if err = repository.UpdatePassword(userId, string(newHashedPassword)); err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusNoContent, nil)
}
