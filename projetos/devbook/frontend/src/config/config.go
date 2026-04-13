package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	ApiUrl          = ""
	AppPort         = 0
	CookiesHashKey  []byte
	CookiesBlockKey []byte
	AuthCookieName  = "auth"
)

func Load() {
	var err error

	if err = godotenv.Load(); err != nil {
		log.Fatal(err)
	}

	AppPort, err = strconv.Atoi(os.Getenv("APP_PORT"))
	if err != nil {
		log.Fatal(err)
	}

	ApiUrl = os.Getenv("API_URL")
	CookiesHashKey = []byte(os.Getenv("COOKIES_HASH_KEY"))
	CookiesBlockKey = []byte(os.Getenv("COOKIES_BLOCK_KEY"))
	AuthCookieName = os.Getenv("AUTH_COOKIE_NAME")
}
