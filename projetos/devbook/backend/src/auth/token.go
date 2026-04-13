package auth

import (
	"backend/src/config"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func CreateToken(userId uint64) (string, error) {
	permissions := jwt.MapClaims{}
	permissions["authorized"] = true
	permissions["exp"] = time.Now().Add(time.Second * time.Duration(config.JwtExpireTimeSeconds)).Unix()
	permissions["user_id"] = userId

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, permissions)

	return token.SignedString(config.JwtSecretKey)
}

func ValidateToken(r *http.Request) error {
	strToken := extractToken(r)
	token, err := jwt.Parse(strToken, getVerificationKey)
	if err != nil {
		return err
	}

	if _, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return nil
	}

	return errors.New("Invalid token")
}

func ExtractUserId(r *http.Request) (uint64, error) {
	strToken := extractToken(r)
	token, err := jwt.Parse(strToken, getVerificationKey)
	if err != nil {
		return 0, err
	}

	if perms, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userId, err := strconv.ParseUint(fmt.Sprintf("%.0f", perms["user_id"]), 10, 64)
		if err != nil {
			return 0, nil
		}

		return userId, nil
	}

	return 0, errors.New("Invalid token")
}

func extractToken(r *http.Request) string {
	token := r.Header.Get("Authorization")

	if len(strings.Split(token, " ")) == 2 {
		return strings.Split(token, " ")[1]
	}

	return ""
}

func getVerificationKey(token *jwt.Token) (any, error) {
	if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
		return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
	}

	return config.JwtSecretKey, nil
}
