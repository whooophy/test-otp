package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/arifkurniawan200/test/otp/cmd/config"
	"github.com/arifkurniawan200/test/otp/internal/domain/repository"
	"github.com/arifkurniawan200/test/otp/internal/domain/usecase"
	"github.com/arifkurniawan200/test/otp/internal/handler"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg := config.LoadConfig("cmd/config/config.json")

	db, err := sql.Open("postgres", cfg.Database.GetDSN())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("Failed to close database connection: %v", err)
		}
	}()

	if err := db.Ping(); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}

	client := redis.NewClient(&redis.Options{
		Addr:     "10.104.0.8:6379", // Redis server address
		Password: "GetHrRedis2025",  // No password by default
		DB:       0,                 // Default database
	})
	if err := client.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	otpRepo := repository.NewPostgresOTPRepository(db)
	otpUc := usecase.NewOTPUsecase(otpRepo, cfg, client)
	otpHdl := handler.NewOtpHandler(otpUc)

	router := gin.Default()
	setupRoutes(router, &otpHdl)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.Port),
		Handler: router,
	}

	go func() {
		fmt.Printf("Server running on port %s\n", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Failed to start server : %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Stop server with graceful shutdown ...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Success shutdown server")
}

func setupRoutes(r *gin.Engine, h *handler.OTPHandler) {
	api := r.Group("/api/v1")
	{
		api.POST("/otp/request", h.RequestOTP)
		api.POST("/otp/verify", h.VerifyOTP)
	}
}
