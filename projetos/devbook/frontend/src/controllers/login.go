package controllers

import (
	"bytes"
	"encoding/json"
	"frontend/src/cookies"
	"frontend/src/models"
	"frontend/src/requests"
	"frontend/src/responses"
	"net/http"
)

func LoginUser(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	loginData, err := json.Marshal(models.Login{
		Email:    r.FormValue("email"),
		Password: r.FormValue("password"),
	})
	if err != nil {
		responses.JsonResponse(w, http.StatusBadRequest, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	res, err := requests.Request(http.MethodPost, "/login", bytes.NewBuffer(loginData))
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

	var authResponse models.Auth
	if err = json.NewDecoder(res.Body).Decode(&authResponse); err != nil {
		responses.JsonResponse(w, http.StatusUnprocessableEntity, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	if err = cookies.Save(w, authResponse.UserId, authResponse.Token); err != nil {
		responses.JsonResponse(w, http.StatusUnprocessableEntity, responses.ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	responses.JsonResponse(w, http.StatusOK, nil)
}
