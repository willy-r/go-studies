package models

type Login struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Auth struct {
	UserId string `json:"user_id"`
	Token  string `json:"token"`
}

type Password struct {
	NewPassword     string `json:"new_password"`
	CurrentPassword string `json:"current_password"`
}
