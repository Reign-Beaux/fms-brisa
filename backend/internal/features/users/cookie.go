package users

import (
	"fms/internal/platform/rest"
	"net/http"
)

func cookie(value string, secure bool) *http.Cookie {
	return &http.Cookie{Name: rest.UserCookie, Value: value, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: secure, MaxAge: 31536000}
}
func deleteCookie(secure bool) *http.Cookie { c := cookie("", secure); c.MaxAge = -1; return c }
