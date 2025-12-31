package middleware

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/ziad-eliwa/task-manager-api/internal/store"
	"github.com/ziad-eliwa/task-manager-api/internal/utils"
)

type UserMiddleware struct {
	UserStore   store.UserStore
	AuthService *store.AuthService
	ErrLogger   *log.Logger
}

type UserContextKey string

var contextKey = UserContextKey("username")

func SetUser(r *http.Request, username string) *http.Request {
	ctx := context.WithValue(r.Context(), contextKey, username)
	return r.WithContext(ctx)
}

func GetUser(r *http.Request) (string, error) {
	user, ok := r.Context().Value(contextKey).(string)
	if ok == false {
		return "", errors.New("No user was found in Request")
	}
	return user, nil
}

func (um *UserMiddleware) SecureHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' fonts.googleapis.com; font-src fonts.gstatic.com")
		w.Header().Set("Referrer-Policy", "origin-when-cross-origin")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "deny")
		w.Header().Set("X-XSS-Protection", "0")

		next.ServeHTTP(w, r)
	})
}
func (um *UserMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Parse the authentication header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			um.ErrLogger.Printf("Authorization Header Request")
			return
		}

		parts := strings.Split(authHeader, " ")

		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "Invalid Authorization Format", http.StatusUnauthorized)
			return
		}

		tokenString := parts[1]
		
		claims, err := um.AuthService.ValidateAccessToken(tokenString)

		if err != nil {
			if err == store.ErrExpiredToken {
				um.ErrLogger.Printf("Expired Token")
			} else {
				um.ErrLogger.Printf("Invalid Token")
			}
			return
		}

		userStr, ok := claims["username"].(string)

		if !ok {
			um.ErrLogger.Printf("Invalid Token Claims")
			return
		}

		ctx := context.WithValue(r.Context(), contextKey, userStr)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (um *UserMiddleware) RequireUser(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := GetUser(r)

		if err != nil {
			panic(err)
		}

		if user == "" {
			utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "you must be logged in to access this route"})
			return
		}

		next.ServeHTTP(w, r)
	})
}
