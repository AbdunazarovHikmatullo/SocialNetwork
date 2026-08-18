package account

import (
	"database/sql"
	"net/http"
)


func NewApplication(db *sql.DB) http.Handler{
	repo := NewPostgresAccountRepository(db)
	service := NewAccountService(repo)
	handler := NewAccountHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/register", handler.Register)
	mux.HandleFunc("POST /api/login", handler.Login)
	mux.Handle("GET /api/me", AuthMiddleware(http.HandlerFunc(handler.Me)))
	return mux
}