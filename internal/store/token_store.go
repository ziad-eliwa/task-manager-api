package store

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/ziad-eliwa/task-manager-api/internal/pkg/hashing"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type AuthService struct {
	UserStore      UserStore
	JwtSecret      string
	AccessTokenTTL time.Duration
}

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid token")
	ErrExpiredToken       = errors.New("token has expired")
	ErrEmailInUse         = errors.New("email already in use")
	ErrUsernameInUser     = errors.New("username already exists")
)

func (as *AuthService) Login(username, password string) (string, error) {
	user, err := as.UserStore.GetUserByUsername(username)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	exists, err := user.HashedPassword.MatchPassword([]byte(password))

	if !exists {
		return "", ErrInvalidCredentials
	}

	token, err := as.GenerateAccessToken(user)

	if err != nil {
		return "", err
	}

	return token, err
}

func (as *AuthService) Register(username, fullname, email, password string) (*User, error) {
	_, err := as.UserStore.GetUserByUsername(username)

	if err == nil {
		return nil, ErrUsernameInUser
	}

	if !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, err
	}

	var userPassword hashing.Password
	err = userPassword.Set(password)

	user := &User{
		FullName:       fullname,
		Username:       username,
		HashedPassword: userPassword,
		EmailAddress:   email,
		CreatedAt:      time.Now().Format(time.DateTime),
		UpdatedAt:      time.Now().Format(time.DateTime),
	}

	user, err = as.UserStore.CreateUser(user)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (as *AuthService) GenerateAccessToken(user *User) (string, error) {
	expirationTime := time.Now().Add(as.AccessTokenTTL)

	claims := jwt.MapClaims{
		"username":  user.Username,
		"email":     user.EmailAddress,
		"exp":       expirationTime.Unix(),
		"issued_at": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(as.JwtSecret))

	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (as *AuthService) ValidateAccessToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(as.JwtSecret), nil
	})

	if err != nil {
		fmt.Println(err)
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, ErrInvalidToken
}
