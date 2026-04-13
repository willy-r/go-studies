package cookies

import (
	"frontend/src/config"
	"net/http"
	"time"

	"github.com/gorilla/securecookie"
)

type Cookie struct {
	UserId string
	Token  string
}

var s *securecookie.SecureCookie

func Configure() {
	s = securecookie.New(config.CookiesHashKey, config.CookiesBlockKey)
}

func Save(w http.ResponseWriter, userId, token string) error {
	data := Cookie{
		UserId: userId,
		Token:  token,
	}

	encoded, err := s.Encode(config.AuthCookieName, data)
	if err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     config.AuthCookieName,
		Value:    encoded,
		Path:     "/",
		HttpOnly: true,
	})

	return nil
}

func Read(r *http.Request) (Cookie, error) {
	cookie, err := r.Cookie(config.AuthCookieName)
	if err != nil {
		return Cookie{}, err
	}

	var data Cookie
	if err = s.Decode(config.AuthCookieName, cookie.Value, &data); err != nil {
		return Cookie{}, err
	}

	return data, nil
}

func Delete(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     config.AuthCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Expires:  time.Unix(0, 0),
	})
}
