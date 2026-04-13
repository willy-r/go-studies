package controllers

import (
	"backend/src/auth"
	"backend/src/database"
	"backend/src/models"
	"backend/src/repositories"
	"backend/src/responses"
	"backend/src/security"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
)

func Login(w http.ResponseWriter, r *http.Request) {
	bodyRequest, err := io.ReadAll(r.Body)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusUnprocessableEntity, err)
		return
	}

	var u models.Login
	if err = json.Unmarshal(bodyRequest, &u); err != nil {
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
	dbUser, err := repository.SearchByEmail(u.Email)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	if err = security.CheckPassword(dbUser.Password, u.Password); err != nil {
		responses.JsonErrorResponse(w, http.StatusUnauthorized, err)
		return
	}

	token, err := auth.CreateToken(dbUser.Id)
	if err != nil {
		responses.JsonErrorResponse(w, http.StatusInternalServerError, err)
		return
	}

	responses.JsonResponse(w, http.StatusOK, models.Auth{
		UserId: strconv.FormatUint(dbUser.Id, 10),
		Token:  token,
	})
}
