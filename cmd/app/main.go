package main

import (
	"database/sql"
	"fmt"
	"log"

	"mkp-backend-test/internal/apps/auth/adapters/persistence"
	"mkp-backend-test/internal/apps/auth/application/usecase"
	"mkp-backend-test/internal/apps/auth/delivery/http"
	"mkp-backend-test/internal/bootstrap"
	"mkp-backend-test/internal/config"
	"mkp-backend-test/internal/shared/auth"

	stPersistence "mkp-backend-test/internal/apps/showtimes/adapters/persistence"
	stUsecase "mkp-backend-test/internal/apps/showtimes/application/usecase"
	stHttp "mkp-backend-test/internal/apps/showtimes/delivery/http"

	_ "github.com/lib/pq"
)

func main() {
	cfg := config.LoadConfig()

	auth.JwtSecret = []byte(cfg.JWTSecret)

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	userRepo := persistence.NewPgUserRepository(db)
	loginUsecase := &usecase.LoginUsecase{UserRepo: userRepo}
	authHandler := &http.AuthHandler{LoginUsecase: loginUsecase}

	stRepo := stPersistence.NewPgShowtimeRepository(db)
	stUsecase := &stUsecase.ShowtimeUsecase{Repo: stRepo}
	stHandler := &stHttp.ShowtimeHandler{Usecase: stUsecase}

	r := bootstrap.SetupRouter(authHandler, stHandler)

	serverAddr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Server running on port %s", cfg.Port)
	if err := r.Run(serverAddr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
