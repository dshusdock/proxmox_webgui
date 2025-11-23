package jwtauthsvc

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/jwtauth/v5"
	"github.com/golang-jwt/jwt/v5"
)

// var secretKey = []byte("secret-key")

var tokenAuth *jwtauth.JWTAuth


func init() {
	slog.Info("Init Token service")
	tokenAuth = jwtauth.New("HS256", []byte("somethingotherthansecrett"), nil, /*jwt.WithAcceptableSkew(30*time.Second)*/)

}

func GetToken() *jwtauth.JWTAuth {
	return tokenAuth
}

func CreateToken(username string) (string, error) {
	// _, tokenString, _ := tokenAuth.Encode(map[string]interface{}{"user_id": username, "exp": time.Now().Add(300*time.Second).Unix()})
	_, tokenString, _ := tokenAuth.Encode(map[string]interface{}{"user_id": username})	
	return tokenString, nil
}

func CreateApiToken(w http.ResponseWriter) string {
	claims := jwt.MapClaims{
		"sub":   "user-123",
		"name":  "Alice",
		"role":  "admin",
		"scope": "read:profile write:posts",
		"iat":   time.Now().Unix(),
		"exp":   time.Now().Add(15 * time.Minute).Unix(), // short-lived access token
	}

	_, accessToken, err := tokenAuth.Encode(claims)
	if err != nil {
		http.Error(w, "could not create token", http.StatusInternalServerError)
		return ""
	}

	return accessToken
}

func requireScope(required string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				_, claims, _ := jwtauth.FromContext(r.Context())
				scopes, _ := claims["scope"].(string)
				if !strings.Contains(" "+scopes+" ", " "+required+" ") {
					http.Error(w, "forbidden", http.StatusForbidden)
					return
				}
				next.ServeHTTP(w, r)
			})
	}
}
