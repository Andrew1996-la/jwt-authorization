package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Секретом подписываем токен и им же его проверяем
var jwtSecret = []byte("super-secret-token")

/*
данные токена

login - запишем логин
jwt.RegisteredClaims - информация о токене
*/
type Claims struct {
	Login string `json:"login"`
	jwt.RegisteredClaims
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello API")
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var user User

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if user.Login == "" {
		http.Error(w, "Login is required", http.StatusBadRequest)
		return
	}

	if user.Password == "" {
		http.Error(w, "Password is required", http.StatusBadRequest)
		return
	}

	if user.Login != "Andrey" || user.Password != "12345" {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	// создаем тело токена с логином и сроком жизни 1 час
	claims := &Claims{
		Login: user.Login,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	// создание токена
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// подпись токена
	signedToken, err := token.SignedString(jwtSecret)
	if err != nil {
		http.Error(w, "could not singed token", http.StatusInternalServerError)
		return
	}

	// отправляем токен
	json.NewEncoder(w).Encode(map[string]string{"token": signedToken})
}

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")

	if authHeader == "" {
		http.Error(w, "Missing Authorization header", http.StatusUnauthorized)
		return
	}

	tokenString := ""
	fmt.Sscanf(authHeader, "Bearer %s", &tokenString)

	claims := &Claims{}
	// проверка jwt токена секретом
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})

	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}
	if !token.Valid {
		http.Error(w, "invalid token", http.StatusUnauthorized)
	}

	fmt.Fprintf(w, claims.Login)
}
