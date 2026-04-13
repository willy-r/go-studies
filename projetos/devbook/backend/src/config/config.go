package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	DbConnString         = ""
	ApiPort              = 0
	JwtSecretKey         []byte
	JwtExpireTimeSeconds = 3600
)

func Load() {
	var err error

	if err = godotenv.Load(); err != nil {
		log.Fatal(err)
	}

	ApiPort, err = strconv.Atoi(os.Getenv("API_PORT"))
	if err != nil {
		log.Fatal(err)
	}

	JwtExpireTimeSeconds, err = strconv.Atoi(os.Getenv("JWT_EXPIRE_TIME_SECONDS"))
	if err != nil {
		log.Fatal(err)
	}

	DbConnString = fmt.Sprintf("%s:%s@tcp(localhost:3306)/%s?charset=utf8mb4&parseTime=true&loc=Local",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	JwtSecretKey = []byte(os.Getenv("JWT_SECRET_KEY"))

}
