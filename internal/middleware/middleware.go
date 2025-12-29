package middleware

import (
	"context"
	"errors"
	"net/http"

	"github.com/ziad-eliwa/task-manager-api/internal/store"
	"github.com/ziad-eliwa/task-manager-api/internal/utils"
)

type UserMiddleware struct {
	UserStore *store.MongoDBUserStore
}

type UserContextKey string

var contextKey = UserContextKey("user")

func SetUser(r *http.Request, user *store.User) *http.Request {
	ctx := context.WithValue(r.Context(), contextKey, user)
	return r.WithContext(ctx)
}

func GetUser(r *http.Request) (*store.User, error) {
	user, ok := r.Context().Value(contextKey).(*store.User)
	if ok == false {
		return nil, errors.New("No user was found in Request")
	}
	return user, nil
}

// Reading JWT happens here
func (um *UserMiddleware) SecureHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' fonts.googleapis.com; font-src fonts.gstatic.com")
		w.Header().Set("Referrer-Policy", "origin-when-cross-origin")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "deny")
		w.Header().Set("X-XSS-Protection", "0")

		next.ServeHTTP(w,r)
	})
}
func (um *UserMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

	})
}

func (um *UserMiddleware) RequireUser(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := GetUser(r)

		if err != nil {
			panic(err)
		}

		if user == store.AnonymousUser {
			utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "you must be logged in to access this route"})
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (um *UserMiddleware) RequireAnonymousUser(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := GetUser(r)

		if err != nil {
			panic(err)
		}

		if user != store.AnonymousUser {
			utils.WriteJSON(w, http.StatusUnauthorized, utils.Envelope{"error": "you are already logged in"})
			return
		}

		next.ServeHTTP(w, r)
	})
}
