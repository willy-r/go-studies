package database

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

// Connect Connects and open database connection
func Connect() (*sql.DB, error) {
	connString := "guser:gpassword@/godb?charset=utf8&parseTime=True&loc=Local"
	db, err := sql.Open("mysql", connString)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	fmt.Println("Connection opened")

	return db, nil
}
