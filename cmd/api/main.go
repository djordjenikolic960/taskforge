package main

import (
	"log"
	"net/http"

	"github.com/djordjenikolic960/taskforge/internal/config"
	httpx "github.com/djordjenikolic960/taskforge/internal/http"
	"github.com/djordjenikolic960/taskforge/internal/repo"
	"github.com/djordjenikolic960/taskforge/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := repo.NewPool(cfg.DBURL)
	config.Must(err)
	defer db.Close()

	userRepo := repo.NewUserRepo(db)
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	authHandlers := httpx.NewAuthHandlers(authService)
	authMiddleware := httpx.AuthMiddleware(cfg.JWTSecret)

	mux := http.NewServeMux()

	// health
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	// auth
	mux.HandleFunc("/signup", authHandlers.Signup)
	mux.HandleFunc("/login", authHandlers.Login)
	mux.Handle("/me", authMiddleware(http.HandlerFunc(authHandlers.Me)))

	log.Printf("listening on :%s\n", cfg.Port)
	config.Must(http.ListenAndServe(":"+cfg.Port, mux))
}
