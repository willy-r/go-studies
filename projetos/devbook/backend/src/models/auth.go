package models

type Login struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Auth struct {
	UserId string `json:"user_id"`
	Token  string `json:"token"`
}
