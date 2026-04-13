package controllers

import (
	"frontend/src/cookies"
	"net/http"
)

func LogoutUser(w http.ResponseWriter, r *http.Request) {
	cookies.Delete(w)
	http.Redirect(w, r, "/login", http.StatusFound)
}
