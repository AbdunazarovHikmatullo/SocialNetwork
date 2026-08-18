package account

import (
	"context"
	"net/http"
	"strings"
)



type contextKet string

const userIDKey contextKet = "userID"


func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "нет токена", http.StatusUnauthorized)
			return 
		}
		
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "не верный формат токена", http.StatusUnauthorized)
			return 
		}

		userID, err := parseToken(parts[1])
		if err != nil {
			http.Error(w, "не действительный токен", http.StatusUnauthorized)
			return 
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func UserIDFromContext(ctx context.Context) (int64, bool){
	userID, ok := ctx.Value(userIDKey).(int64)
	return userID,ok
}