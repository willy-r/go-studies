package server

import (
	"database/database"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type user struct {
	Id    uint32 `json:"id"`
	Nome  string `json:"nome"`
	Email string `json:"email"`
}

// CreateUser Create user on database
func CreateUser(w http.ResponseWriter, r *http.Request) {
	requestBody, err := io.ReadAll(r.Body)
	if err != nil {
		w.Write([]byte("Error on reading request body"))
		return
	}

	var user user
	if err = json.Unmarshal(requestBody, &user); err != nil {
		w.Write([]byte("Error on converting user to struct"))
		return
	}

	db, err := database.Connect()
	if err != nil {
		w.Write([]byte("Error connecting on database"))
		return
	}
	defer db.Close()

	// Prepare statement
	smt, err := db.Prepare("insert into usuarios (nome, email) values (?, ?)")
	if err != nil {
		w.Write([]byte("Error creating statement"))
		return
	}
	defer smt.Close()

	result, err := smt.Exec(user.Nome, user.Email)
	if err != nil {
		w.Write([]byte("Error creating user"))
		return
	}

	resultId, err := result.LastInsertId()
	if err != nil {
		w.Write([]byte("Error getting inserted id"))
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(fmt.Sprintf("User %d created sucessfully", resultId)))
}

// GetUsers Get all saved users
func GetUsers(w http.ResponseWriter, r *http.Request) {
	db, err := database.Connect()
	if err != nil {
		w.Write([]byte("Error connecting on database"))
		return
	}
	defer db.Close()

	rows, err := db.Query("select * from usuarios")
	if err != nil {
		w.Write([]byte("Error getting users"))
		return
	}
	defer rows.Close()

	var users []user
	for rows.Next() {
		var user user

		if err := rows.Scan(&user.Id, &user.Nome, &user.Email); err != nil {
			w.Write([]byte("Error scanning user"))
			return
		}

		users = append(users, user)
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(users); err != nil {
		w.Write([]byte("Error converting users to JSON"))
		return
	}
}

// GetUser Get specific user
func GetUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)

	id, err := strconv.ParseUint(params["id"], 10, 32)
	if err != nil {
		w.Write([]byte("Error converting id param to int"))
		return
	}

	db, err := database.Connect()
	if err != nil {
		w.Write([]byte("Error connecting on database"))
		return
	}
	defer db.Close()

	row, err := db.Query("select * from usuarios where id = ?", id)
	if err != nil {
		w.Write([]byte("Error getting user"))
		return
	}
	defer row.Close()

	var user user

	if row.Next() {
		if err := row.Scan(&user.Id, &user.Nome, &user.Email); err != nil {
			w.Write([]byte("Error scanning user"))
			return
		}
	}

	if user.Id == 0 {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, "User with id %d not found", id)
		return
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(user); err != nil {
		w.Write([]byte("Error converting user to JSON"))
		return
	}
}

// UpdateUser Update user on database
func UpdateUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)

	id, err := strconv.ParseUint(params["id"], 10, 32)
	if err != nil {
		w.Write([]byte("Error converting id param to int"))
		return
	}

	requestBody, err := io.ReadAll(r.Body)
	if err != nil {
		w.Write([]byte("Error on reading request body"))
		return
	}

	var user user
	if err = json.Unmarshal(requestBody, &user); err != nil {
		w.Write([]byte("Error on converting user to struct"))
		return
	}

	db, err := database.Connect()
	if err != nil {
		w.Write([]byte("Error connecting on database"))
		return
	}
	defer db.Close()

	// Prepare statement
	smt, err := db.Prepare("update usuarios set nome = ?, email = ? where id = ?")
	if err != nil {
		w.Write([]byte("Error creating statement"))
		return
	}
	defer smt.Close()

	result, err := smt.Exec(user.Nome, user.Email, id)
	if err != nil {
		w.Write([]byte("Error updating user"))
		return
	}

	affectedRows, err := result.RowsAffected()
	if err != nil {
		w.Write([]byte("Error getting affected rows"))
		return
	}

	if affectedRows == 0 {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, "User with id %d not found", id)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DeleteUser Delete specific user
func DeleteUser(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)

	id, err := strconv.ParseUint(params["id"], 10, 32)
	if err != nil {
		w.Write([]byte("Error converting id param to int"))
		return
	}

	db, err := database.Connect()
	if err != nil {
		w.Write([]byte("Error connecting on database"))
		return
	}
	defer db.Close()

	// Prepare statement
	smt, err := db.Prepare("delete from usuarios where id = ?")
	if err != nil {
		w.Write([]byte("Error creating statement"))
		return
	}
	defer smt.Close()

	result, err := smt.Exec(id)
	if err != nil {
		w.Write([]byte("Error deleting user"))
		return
	}

	affectedRows, err := result.RowsAffected()
	if err != nil {
		w.Write([]byte("Error getting affected rows"))
		return
	}

	if affectedRows == 0 {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, "User with id %d not found", id)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
