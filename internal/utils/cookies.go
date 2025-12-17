package utils

import (
	"net/http"
	"os"
	"time"
)

func CreateSecureCookie(name, value string, expiresAt time.Time) *http.Cookie {
	isHTTPS := os.Getenv("ENABLE_HTTPS") == "true" || os.Getenv("HTTPS_ENABLED") == "true"
	
	cookie := &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   isHTTPS,
	}
	
	return cookie
}

func DeleteCookie(name string) *http.Cookie {
	cookie := &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		Expires:  time.Now().Add(-time.Hour),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}
	
	isHTTPS := os.Getenv("ENABLE_HTTPS") == "true" || os.Getenv("HTTPS_ENABLED") == "true"
	cookie.Secure = isHTTPS
	
	return cookie
}
