package paymentprocessor

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gorilla/sessions"
	"github.com/pkg/errors"
)

// CreateSession creates a new session
func CreateSession() *sessions.Session {
	return sessions.New("paymentprocessor-session-store")
}

// GetSessionCookieName returns the name of the session cookie
func GetSessionCookieName() string {
	return "paymentprocessor-session"
}

// GetCSRFToken returns a new CSRF token
func GetCSRFToken() string {
	return token()
}

func token() string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp": time.Now().Add(15 * time.Minute).Unix(),
	})
	return token.SignedString([]byte("secretkey"))
}

// ValidateCSRFToken validates the CSRF token
func ValidateCSRFToken(r *http.Request, token string) error {
	if token == "" {
		return errors.New("csrf token is required")
	}

	if r.Header.Get("X-CSRF-Token")!= token {
		return errors.New("csrf token does not match")
	}

	return nil
}

// GetIPAddress returns the IP address of the request
func GetIPAddress(r *http.Request) string {
	ip := r.Header.Get("X-Forwarded-For")
	if ip == "" {
		ip = r.RemoteAddr
	}
	return ip
}

// GetUserAgent returns the user agent of the request
func GetUserAgent(r *http.Request) string {
	return r.Header.Get("User-Agent")
}

// GetReferer returns the referer of the request
func GetReferer(r *http.Request) string {
	return r.Header.Get("Referer")
}

// GetURL returns the URL of the request
func GetURL(r *http.Request) string {
	return r.URL.String()
}

// GetQueryParams returns the query parameters of the request
func GetQueryParams(r *http.Request) map[string][]string {
	return r.URL.Query()
}

// GetCookie returns the value of a cookie
func GetCookie(r *http.Request, name string) string {
	cookie, err := r.Cookie(name)
	if err!= nil {
		return ""
	}
	return cookie.Value
}

// GetIntFromQuery returns an integer value from a query parameter
func GetIntFromQuery(r *http.Request, name string) int {
	value := r.URL.Query().Get(name)
	if value == "" {
		return 0
	}
	i, err := strconv.Atoi(value)
	if err!= nil {
		return 0
	}
	return i
}

// GetFloatFromQuery returns a float value from a query parameter
func GetFloatFromQuery(r *http.Request, name string) float64 {
	value := r.URL.Query().Get(name)
	if value == "" {
		return 0
	}
	f, err := strconv.ParseFloat(value, 64)
	if err!= nil {
		return 0
	}
	return f
}

// GetBoolFromQuery returns a boolean value from a query parameter
func GetBoolFromQuery(r *http.Request, name string) bool {
	value := r.URL.Query().Get(name)
	if value == "" {
		return false
	}
	if strings.ToLower(value) == "true" {
		return true
	}
	return false
}

// GetBoolFromCookie returns a boolean value from a cookie
func GetBoolFromCookie(r *http.Request, name string) bool {
	value := GetCookie(r, name)
	if value == "" {
		return false
	}
	if strings.ToLower(value) == "true" {
		return true
	}
	return false
}

// LogError logs an error
func LogError(err error) {
	log.Println(err)
}

// LogInfo logs an info message
func LogInfo(message string) {
	log.Println(message)
}

// LogDebug logs a debug message
func LogDebug(message string) {
	log.Println(message)
}